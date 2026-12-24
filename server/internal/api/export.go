package api

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"englea/internal/store"

	"github.com/gin-gonic/gin"
)

var csvCoreColumns = []string{"拼写", "词性", "释义", "备注"}

func (h *handlers) exportDeck(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	format := c.DefaultQuery("format", "json")
	if format != "json" && format != "csv" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "导出格式无效"})
		return
	}
	export, err := h.store.ExportDeck(c.Request.Context(), deckID)
	if err != nil {
		writeError(c, err)
		return
	}

	var body []byte
	var contentType string
	if format == "json" {
		body, err = json.MarshalIndent(export, "", "  ")
		contentType = "application/json; charset=utf-8"
	} else {
		body, err = exportCSV(export)
		contentType = "text/csv; charset=utf-8"
	}
	if err != nil {
		writeError(c, err)
		return
	}

	c.Header("Content-Disposition", contentDisposition(export.Name, format))
	c.Data(http.StatusOK, contentType, body)
}

// contentDisposition builds an attachment header that survives non-ASCII deck
// names (RFC 5987) while keeping a plain ASCII fallback.
func contentDisposition(name, format string) string {
	safe := strings.Map(func(r rune) rune {
		switch r {
		case '/', '\\', ':', '*', '?', '"', '<', '>', '|':
			return '_'
		}
		if r < 0x20 {
			return '_'
		}
		return r
	}, strings.TrimSpace(name))
	if safe == "" {
		safe = "deck"
	}
	filename := fmt.Sprintf("%s-%s.%s", safe, time.Now().Format("20060102"), format)
	return fmt.Sprintf("attachment; filename=\"%s\"; filename*=UTF-8''%s",
		"deck."+format, strings.ReplaceAll(url.QueryEscape(filename), "+", "%20"))
}

// exportCSV writes one row per sense × note combination, repeating the spelling
// and custom field values so a row is self-contained in a spreadsheet.
func exportCSV(export store.DeckExport) ([]byte, error) {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	header := append([]string{}, csvCoreColumns...)
	for _, f := range export.Fields {
		header = append(header, f.Name)
	}
	if err := w.Write(header); err != nil {
		return nil, err
	}

	for _, word := range export.Words {
		values := make([]string, len(export.Fields))
		for _, v := range word.CustomFieldValues {
			for i, f := range export.Fields {
				if f.Name != v.Name {
					continue
				}
				if v.Text != nil {
					values[i] = *v.Text
				}
				if len(v.OptionLabels) > 0 {
					values[i] = strings.Join(v.OptionLabels, store.MultiOptionSeparator)
				}
				break
			}
		}

		senses := word.Senses
		if len(senses) == 0 {
			senses = []store.Sense{{}}
		}
		notes := word.Notes
		if len(notes) == 0 {
			notes = []string{""}
		}
		for _, s := range senses {
			for _, n := range notes {
				row := append([]string{word.Spelling, string(s.Pos), s.Definition, n}, values...)
				if err := w.Write(row); err != nil {
					return nil, err
				}
			}
		}
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
