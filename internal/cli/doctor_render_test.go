package cli

import (
	"io"

	"github.com/aam9063/alicante-cli/internal/app"
)

// renderDoctorTextR is the readable renderer, exported for the golden test.
func renderDoctorTextR(w io.Writer, res app.DoctorResult) error {
	return renderDoctorText(w, res)
}
