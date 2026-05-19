package core_test

import (
	"testing"

	"github.com/jdtangney/gedcom/html/core"
)

func TestHorizontalRule_WriteHTMLTo(t *testing.T) {
	c := testComponent(t, "HorizontalRule")

	c(core.NewHorizontalRule()).Returns("<hr/>")
}
