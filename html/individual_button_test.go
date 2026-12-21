package html_test

import (
	"testing"

	"github.com/jdtangney/gedcom"
	"github.com/jdtangney/gedcom/html"
)

func TestIndividualButton_WriteHTMLTo(t *testing.T) {
	doc := gedcom.NewDocument()
	elliot := individual(doc, "P1", "Elliot /Chance/", "4 Jan 1843", "17 Mar 1907")

	c := testComponent(t, "IndividualButton")

	c(html.NewIndividualButton(doc, elliot, html.LivingVisibilityPlaceholder, nil)).
		Returns("<button class=\"btn btn-outline-info btn-block\" onclick=\"location.href='chance-elliot.html'\" type=\"button\"><strong>Chance, Elliot</strong><br/><em>b.</em> 4 Jan 1843&nbsp;&nbsp;&nbsp;<em>d.</em> 17 Mar 1907&nbsp;</button>")
}
