package docx

import (
	"bytes"
	"encoding/xml"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRun_AddTab(t *testing.T) {
	rd := setupRootDoc(t)
	run := rd.AddParagraph("").AddRun()

	got := run.AddTab()

	// chaining
	assert.Same(t, run, got, "AddTab should return the same Run for chaining")

	// one child, and it is a Tab
	assert.Len(t, run.ct.Children, 1)
	assert.NotNil(t, run.ct.Children[0].Tab)

	// marshal round-trip: emitted XML contains a <w:tab> element.
	// We assert on the opening tag prefix, not on <w:tab/> specifically,
	// because ctypes.Empty marshals via EncodeElement("", start) which
	// emits <w:tab></w:tab> — both forms are semantically equivalent.
	var buf bytes.Buffer
	enc := xml.NewEncoder(&buf)
	assert.NoError(t, run.ct.MarshalXML(enc, xml.StartElement{Name: xml.Name{Local: "w:r"}}))
	assert.NoError(t, enc.Flush())
	assert.Contains(t, buf.String(), "<w:tab>",
		"expected <w:tab> in marshaled XML")
}

func TestRun_AddTab_MultipleTabs(t *testing.T) {
	rd := setupRootDoc(t)
	run := rd.AddParagraph("").AddRun()

	run.AddTab().AddTab().AddTab()

	assert.Len(t, run.ct.Children, 3)
	for i, c := range run.ct.Children {
		assert.NotNil(t, c.Tab, "child %d should be a Tab", i)
	}
}
