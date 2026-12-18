package pdftext

import (
	"reflect"
	"strings"
	"testing"
)

func TestPartitionNumberedHeaders(t *testing.T) {
	text := strings.Join([]string{
		"Exposición de motivos.",
		"Artículo 1º.- Primero",
		"Cuerpo del artículo uno.",
		"Artículo 2.- Segundo",
		"Cuerpo del artículo dos.",
	}, "\n")
	arts := Partition(text)
	if len(arts) != 2 {
		t.Fatalf("len(articles) = %d, want 2", len(arts))
	}
	if arts[0].Number == nil || *arts[0].Number != "1" {
		t.Errorf("articles[0].Number = %v, want \"1\"", arts[0].Number)
	}
	if arts[1].Number == nil || *arts[1].Number != "2" {
		t.Errorf("articles[1].Number = %v, want \"2\"", arts[1].Number)
	}
	if arts[0].Heading == nil || *arts[0].Heading != "Primero" {
		t.Errorf("articles[0].Heading = %v, want \"Primero\"", arts[0].Heading)
	}
	if !strings.Contains(arts[0].Text, "Cuerpo del artículo uno") ||
		strings.Contains(arts[0].Text, "artículo dos") {
		t.Errorf("articles[0].Text = %q, want only the first article body", arts[0].Text)
	}
	if !strings.Contains(arts[1].Text, "Cuerpo del artículo dos") {
		t.Errorf("articles[1].Text = %q, want the second article body", arts[1].Text)
	}
}

func TestPartitionArtDotForm(t *testing.T) {
	// The texto refundido of the plan general numbers its articles
	// "Art. N Heading" with no ordinal and no separator.
	text := strings.Join([]string{
		"TITULO I NORMAS GENERALES",
		"Art. 1 Significado del Plan General",
		"El plan general tiene el significado que se dice.",
		"Art. 2 Contenido e interpretación",
		"El contenido se interpreta conforme a lo dispuesto.",
	}, "\n")
	arts := Partition(text)
	if len(arts) != 2 {
		t.Fatalf("len(articles) = %d, want 2", len(arts))
	}
	if arts[0].Number == nil || *arts[0].Number != "1" {
		t.Errorf("articles[0].Number = %v, want \"1\"", arts[0].Number)
	}
	if arts[0].Heading == nil || *arts[0].Heading != "Significado del Plan General" {
		t.Errorf("articles[0].Heading = %v, want the article title", arts[0].Heading)
	}
}

func TestPartitionUnnumberedArticleKeepsNullNumber(t *testing.T) {
	// P-04: the partition never invents a number; an article the partition
	// cannot number keeps number null ("Artículo único").
	text := "Artículo único\nSolo hay un artículo en esta norma.\n"
	arts := Partition(text)
	if len(arts) != 1 {
		t.Fatalf("len(articles) = %d, want 1", len(arts))
	}
	if arts[0].Number != nil {
		t.Errorf("Number = %v, want nil", arts[0].Number)
	}
	if !strings.Contains(arts[0].Text, "Solo hay un artículo") {
		t.Errorf("Text = %q, want the article body", arts[0].Text)
	}
}

func TestPartitionIgnoresProseReferences(t *testing.T) {
	text := strings.Join([]string{
		"Artículo 1.- Objeto",
		"Se regirá por lo previsto en el artículo 14 de la Ley 39/2015.",
		"Además, conforme al Artículo 74.2.quáter del TRLHL, se aplica lo dicho.",
		"Y remite al Artículo 1º apartado f) de esta misma norma.",
	}, "\n")
	arts := Partition(text)
	if len(arts) != 1 {
		t.Fatalf("len(articles) = %d, want 1 (the references are prose): %+v", len(arts), arts)
	}
}

func TestPartitionKeepsTheBodyRunNotTheIndex(t *testing.T) {
	// A norm with an index: the index lists the same articles as the body.
	// The partition keeps the run whose headers span the most text (the
	// body), so the article text is real prose, not index fragments.
	text := strings.Join([]string{
		"ÍNDICE",
		"Artículo 1. Uno.",
		"Artículo 2. Dos.",
		"Artículo 3. Tres.",
		"TÍTULO PRELIMINAR",
		"Artículo 1. Uno.",
		"Cuerpo extenso del artículo uno de la norma con su contenido completo.",
		"Artículo 2. Dos.",
		"Cuerpo extenso del artículo dos de la norma con su contenido completo.",
		"Artículo 3. Tres.",
		"Cuerpo extenso del artículo tres de la norma con su contenido completo.",
	}, "\n")
	arts := Partition(text)
	if len(arts) != 3 {
		t.Fatalf("len(articles) = %d, want 3", len(arts))
	}
	for i, want := range []string{"uno", "dos", "tres"} {
		if !strings.Contains(arts[i].Text, "Cuerpo extenso del artículo "+want) {
			t.Errorf("articles[%d].Text = %q, want the body text", i, arts[i].Text)
		}
	}
}

func TestPartitionTracksPath(t *testing.T) {
	text := strings.Join([]string{
		"TÍTULO I. DISPOSICIONES GENERALES",
		"CAPÍTULO I. Objeto",
		"Sección 1ª Ámbito",
		"Artículo 1.- Primero",
		"Cuerpo uno.",
		"Sección 2ª Excepciones",
		"Artículo 2.- Segundo",
		"Cuerpo dos.",
		"TÍTULO II. RÉGIMEN SANCIONADOR",
		"Artículo 3.- Tercero",
		"Cuerpo tres.",
	}, "\n")
	arts := Partition(text)
	if len(arts) != 3 {
		t.Fatalf("len(articles) = %d, want 3", len(arts))
	}
	want1 := []string{"TÍTULO I. DISPOSICIONES GENERALES", "CAPÍTULO I. Objeto", "Sección 1ª Ámbito"}
	if !reflect.DeepEqual(arts[0].Path, want1) {
		t.Errorf("articles[0].Path = %v, want %v", arts[0].Path, want1)
	}
	want2 := []string{"TÍTULO I. DISPOSICIONES GENERALES", "CAPÍTULO I. Objeto", "Sección 2ª Excepciones"}
	if !reflect.DeepEqual(arts[1].Path, want2) {
		t.Errorf("articles[1].Path = %v, want %v", arts[1].Path, want2)
	}
	// A new TÍTULO resets the capítulo and the sección in force.
	want3 := []string{"TÍTULO II. RÉGIMEN SANCIONADOR"}
	if !reflect.DeepEqual(arts[2].Path, want3) {
		t.Errorf("articles[2].Path = %v, want %v", arts[2].Path, want3)
	}
}

func TestPartitionWithoutArticles(t *testing.T) {
	if arts := Partition("BOP nº 77 de 24/04/2017\nAviso de la Concejalía de Deportes.\n"); len(arts) != 0 {
		t.Errorf("len(articles) = %d, want 0", len(arts))
	}
}

func TestPartitionReorderedOrdinalHeader(t *testing.T) {
	// One captured ordenanza fiscal prints its header with the separator
	// before the number: "Artículo.- 7º. Reducciones y bonificaciones."
	text := strings.Join([]string{
		"Artículo 6º.- Tarifas.",
		"La cuota se liquida según las tarifas.",
		"Artículo.- 7º. Reducciones y bonificaciones.",
		"La bonificación es del cincuenta por ciento.",
	}, "\n")
	arts := Partition(text)
	if len(arts) != 2 {
		t.Fatalf("len(articles) = %d, want 2", len(arts))
	}
	if arts[1].Number == nil || *arts[1].Number != "7" {
		t.Errorf("articles[1].Number = %v, want \"7\"", arts[1].Number)
	}
	if arts[1].Heading == nil || *arts[1].Heading != "Reducciones y bonificaciones" {
		t.Errorf("articles[1].Heading = %v, want the article heading", arts[1].Heading)
	}
}
