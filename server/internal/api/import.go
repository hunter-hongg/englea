package api

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"englea/internal/store"

	"github.com/gin-gonic/gin"
)

func (h *handlers) importDeck(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	var req struct {
		Format  string `json:"format"`
		Content string `json:"content"`
	}
	if !bindJSON(c, &req) {
		return
	}
	if req.Format != "json" && req.Format != "csv" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "导入格式无效"})
		return
	}
	if strings.TrimSpace(req.Content) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "文件为空"})
		return
	}

	var input store.DeckImport
	var err error
	if req.Format == "json" {
		if err = json.Unmarshal([]byte(req.Content), &input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "导入文件格式无效"})
			return
		}
	} else {
		input, err = parseImportCSV(req.Content)
		if err != nil {
			writeError(c, err)
			return
		}
	}

	result, err := h.store.ImportDeck(c.Request.Context(), deckID, input)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// parseImportCSV maps header names to columns. "拼写" continues the previous
// word when empty, so a word with several senses can span several rows.
func parseImportCSV(content string) (store.DeckImport, error) {
	rows, err := csv.NewReader(strings.NewReader(content)).ReadAll()
	if err != nil {
		return store.DeckImport{}, store.BadRequest("CSV 格式无效")
	}
	if len(rows) == 0 {
		return store.DeckImport{}, store.BadRequest("文件为空")
	}

	header := rows[0]
	col := make(map[string]int, len(header))
	for i, name := range header {
		key := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(name, "\ufeff")))
		if key != "" {
			col[key] = i
		}
	}
	for _, required := range []string{"拼写", "词性", "释义"} {
		if _, ok := col[required]; !ok {
			return store.DeckImport{}, store.BadRequest(fmt.Sprintf("CSV 表头缺少必需列“%s”", required))
		}
	}

	fieldNames := make([]string, 0)
	for _, name := range header {
		trimmed := strings.TrimSpace(strings.TrimPrefix(name, "\ufeff"))
		key := strings.ToLower(trimmed)
		if trimmed == "" || isCoreColumn(key) {
			continue
		}
		fieldNames = append(fieldNames, trimmed)
	}

	input := store.DeckImport{
		Fields: make([]store.DeckImportField, 0, len(fieldNames)),
		Words:  make([]store.DeckImportWord, 0, len(rows)-1),
	}
	// Columns carry no type: the store reuses the target deck's field when it
	// exists and creates a free-text field otherwise.
	for _, name := range fieldNames {
		input.Fields = append(input.Fields, store.DeckImportField{Name: name})
	}

	cell := func(row []string, key string) string {
		i, ok := col[key]
		if !ok || i >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[i])
	}

	for i, row := range rows[1:] {
		line := i + 2
		if allBlank(row) {
			continue
		}
		word := store.DeckImportWord{SourceLine: line}
		if i := col["拼写"]; i < len(row) {
			word.Spelling = strings.TrimSpace(row[i])
		}
		if word.Spelling == "" {
			if len(input.Words) == 0 {
				return store.DeckImport{}, store.BadRequest(fmt.Sprintf("第 %d 行：拼写不能为空", line))
			}
			target := &input.Words[len(input.Words)-1]
			target.Senses = append(target.Senses, senseFromRow(cell, row))
			if note := cell(row, "备注"); note != "" {
				target.Notes = append(target.Notes, note)
			}
			continue
		}

		word.Senses = []store.SenseInput{senseFromRow(cell, row)}
		if note := cell(row, "备注"); note != "" {
			word.Notes = []string{note}
		}
		word.CustomFieldValues = make([]store.DeckImportValue, 0, len(fieldNames))
		for _, name := range fieldNames {
			raw := cell(row, strings.ToLower(name))
			if raw == "" {
				continue
			}
			text := raw
			word.CustomFieldValues = append(word.CustomFieldValues, store.DeckImportValue{Name: name, Text: &text})
		}
		input.Words = append(input.Words, word)
	}

	if len(input.Words) == 0 {
		return store.DeckImport{}, store.BadRequest("文件为空")
	}
	return input, nil
}

func senseFromRow(cell func([]string, string) string, row []string) store.SenseInput {
	return store.SenseInput{Pos: cell(row, "词性"), Definition: cell(row, "释义")}
}

func isCoreColumn(key string) bool {
	for _, name := range csvCoreColumns {
		if key == strings.ToLower(name) {
			return true
		}
	}
	return false
}

func allBlank(row []string) bool {
	for _, c := range row {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}
