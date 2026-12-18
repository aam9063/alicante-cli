package mcp

import (
	"context"
	"strings"

	"github.com/aam9063/alicante-cli/internal/errs"
)

// This file holds the prompts of ARRANQUE §9 (MCP-02): three MCP prompt
// templates that arm the agent's message — what to ask and with which tool
// or resource — and execute nothing (S6): no data invented, no network, no
// promise the CLI does not keep. The appointment prompt says the cita
// writes always ask the person by elicitation and never take a confirm from
// the agent (owner decision 2026-12-18, superseding D-05); the oposición
// prompt says the status history is what this program observed (as OPO-02
// does); the normativa prompt points at the search tool and the two
// resources.

// Prompt is one prompt template of the server: a name, its arguments and a
// handler that renders the message. A prompt never reads data, so its
// handler needs nothing from the use-case layer.
type Prompt struct {
	Name string
	// Description is the Spanish description prompts/list shows.
	Description string
	// Args are the arguments the client fills; the SDK refuses a
	// prompts/get that misses one marked Required.
	Args []PromptArg
	// Handler renders the message for one prompts/get.
	Handler PromptHandler
}

// PromptArg is one argument of a prompt template.
type PromptArg struct {
	Name        string
	Description string
	Required    bool
}

// PromptMessage is one message of the rendered prompt.
type PromptMessage struct {
	// Role is "user" for every prompt of this server.
	Role string
	Text string
}

// PromptResult is what a prompt handler answers: the rendered messages.
type PromptResult struct {
	Messages []PromptMessage
}

// PromptHandler answers one prompts/get for a prompt template. args holds
// what the client filled; a returned error is a protocol error, so handlers
// convert their refusals into typed errors of internal/errs.
type PromptHandler func(ctx context.Context, args map[string]string) (PromptResult, error)

// addPrompt registers one prompt under the same discipline as the tools: a
// prompt always carries a name, a description and a handler, its argument
// names cannot repeat, and two prompts cannot answer the same name.
func (r *Registry) addPrompt(p Prompt) error {
	if p.Name == "" {
		return errs.New(errs.TypeInternal, "mcp: prompt with no name")
	}
	if p.Description == "" {
		return errs.New(errs.TypeInternal, "mcp: prompt "+p.Name+" with no description")
	}
	if p.Handler == nil {
		return errs.New(errs.TypeInternal, "mcp: prompt "+p.Name+" with no handler")
	}
	seen := map[string]bool{}
	for _, a := range p.Args {
		if a.Name == "" || a.Description == "" {
			return errs.New(errs.TypeInternal, "mcp: prompt "+p.Name+" carries an incomplete argument")
		}
		if seen[a.Name] {
			return errs.New(errs.TypeInternal, "mcp: prompt "+p.Name+" repeats the argument "+a.Name)
		}
		seen[a.Name] = true
	}
	for _, existing := range r.prompts {
		if existing.Name == p.Name {
			return errs.New(errs.TypeInternal, "mcp: duplicate prompt name "+p.Name)
		}
	}
	r.prompts = append(r.prompts, p)
	return nil
}

// Prompts returns the registered prompts in registration order.
func (r *Registry) Prompts() []Prompt {
	out := make([]Prompt, len(r.prompts))
	copy(out, r.prompts)
	return out
}

// readPrompts lists the three prompts of §9 (S2) in a stable order.
func readPrompts() []Prompt {
	return []Prompt{
		promptNormativa(),
		promptOposicion(),
		promptCita(),
	}
}

// promptNormativa is «¿qué dice la normativa sobre...?» (S2): it arms the
// question, points the agent at regs_search and at the two resources of §9
// for the verbatim text, and forbids inventing or paraphrasing what the
// index does not have.
func promptNormativa() Prompt {
	return Prompt{
		Name:        "normativa_pregunta",
		Description: "Arma la pregunta «¿qué dice la normativa municipal de Alicante sobre…?» para el agente: busca en el índice local con regs_search y cita el texto exacto de los resources de normativa. No ejecuta nada.",
		Args: []PromptArg{
			{Name: "tema", Description: "el tema que se pregunta (por ejemplo, terrazas o ruido)", Required: true},
		},
		Handler: func(_ context.Context, args map[string]string) (PromptResult, error) {
			tema, err := promptArg(args, "tema")
			if err != nil {
				return PromptResult{}, err
			}
			text := "¿Qué dice la normativa municipal de Alicante sobre " + tema + "?\n\n" +
				"Contesta solo con lo que el índice local de normativa contiene (lo rellena `alicante regs sync`, que se ejecuta desde la CLI, nunca desde este servidor):\n" +
				"1. Busca el tema con la herramienta regs_search.\n" +
				"2. Para citar, lee los resources alicante://regs/<id> (la norma) y alicante://regs/<id>/articles/<n> (un artículo): el texto que sirven es el indexado, sin reescribir, y así se cita.\n" +
				"3. Cita cada afirmación con la norma (id y título) y el número de artículo. Si el índice no contiene nada sobre el tema, dilo tal cual: no inventes, no resumas ni parafrasees el texto de los artículos."
			return PromptResult{Messages: []PromptMessage{{Role: "user", Text: text}}}, nil
		},
	}
}

// promptOposicion is «estado de mi oposición» (S2): it arms the question and
// says the status history is what this program observed (OPO-02), never
// what the agent deduces or completes.
func promptOposicion() Prompt {
	return Prompt{
		Name:        "oposicion_estado",
		Description: "Arma la pregunta «¿cómo va mi oposición?» para el agente: consulta la convocatoria con job_show y presenta el historial de estados tal como este programa lo ha observado. No ejecuta nada.",
		Args: []PromptArg{
			{Name: "convocatoria", Description: "el identificador de la convocatoria, AÑO/NCONV (por ejemplo, 2025/34)", Required: true},
		},
		Handler: func(_ context.Context, args map[string]string) (PromptResult, error) {
			conv, err := promptArg(args, "convocatoria")
			if err != nil {
				return PromptResult{}, err
			}
			text := "¿Cómo va mi oposición " + conv + "?\n\n" +
				"El estado y el historial que des son solo lo que este programa ha observado en las fuentes oficiales, igual que hace `alicante jobs show " + conv + "`:\n" +
				"1. Consulta la convocatoria con la herramienta job_show (y jobs_list si el identificador no encaja).\n" +
				"2. Presenta el estado, cada hito con su fecha y los documentos tal como llegan en la respuesta; el historial es lo observado, no lo deducido.\n" +
				"3. Lo que la respuesta no traiga, dilo en lugar de completarlo: no inventes plazos, publicaciones ni resultados."
			return PromptResult{Messages: []PromptMessage{{Role: "user", Text: text}}}, nil
		},
	}
}

// promptCita is «preparar una cita» (S2, owner decision 2026-12-18): it
// arms the question, walks the agent through the read tools of the cita row,
// and states the safeguard preserved in MCP: the writes always ask the
// person by elicitation and never take a confirm from the agent.
func promptCita() Prompt {
	return Prompt{
		Name:        "cita_preparar",
		Description: "Arma la petición «prepárame una cita» para el agente: consulta servicios y huecos con las herramientas de lectura y, si la persona dice sí, reserva o anula con appointments_book/appointments_cancel, que le preguntan por elicitation de MCP y nunca aceptan un confirm del agente. No ejecuta nada.",
		Args: []PromptArg{
			{Name: "gestion", Description: "la gestión para la que se prepara la cita (por ejemplo, la renovación del padrón)", Required: true},
		},
		Handler: func(_ context.Context, args map[string]string) (PromptResult, error) {
			gestion, err := promptArg(args, "gestion")
			if err != nil {
				return PromptResult{}, err
			}
			text := "Ayúdame a preparar una cita para " + gestion + ".\n\n" +
				"Este servidor reserva y anula solo con el sí de la persona: `appointments_book` y `appointments_cancel` le preguntan por elicitation de MCP enseñando el resumen, y nunca aceptan un `confirm` del agente; si tu cliente no soporta la elicitation, la reserva o la anulación las hace ella con la CLI y `--confirm`. Prepara la cita así:\n" +
				"1. Lista las gestiones con la herramienta appointments_services y encuentra la que encaja (usa el área si la persona la nombra).\n" +
				"2. Consulta los huecos con appointments_slots (un día) o appointments_next (el primer hueco).\n" +
				"3. Enseña a la persona los huecos que hay; si dice sí, llama a `appointments_book` (o a `appointments_cancel` para anular) y deja que la elicitation le pregunte. Si tu cliente no soporta la elicitation, dale el comando exacto `alicante cita reservar SERVICIO --date AAAA-MM-DD --time HH:MM --profile NOMBRE --confirm` para que lo ejecute ella."
			return PromptResult{Messages: []PromptMessage{{Role: "user", Text: text}}}, nil
		},
	}
}

// promptArg reads one argument of a prompt template: the SDK refuses a
// prompts/get that misses a required argument, and the handler refuses an
// empty one, so a rendered message never carries an unfilled gap.
func promptArg(args map[string]string, name string) (string, error) {
	v, ok := args[name]
	if !ok {
		return "", errs.Newf(errs.TypeUsage, "El prompt necesita el argumento «%s».", name)
	}
	v = strings.TrimSpace(v)
	if v == "" {
		return "", errs.Newf(errs.TypeUsage, "El argumento «%s» del prompt está vacío: dime el valor y vuelvo a armar el mensaje.", name)
	}
	return v, nil
}
