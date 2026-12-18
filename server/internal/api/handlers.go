package api

import (
	"errors"
	"log"
	"net/http"
	"strconv"

	"englea/internal/store"

	"github.com/gin-gonic/gin"
)

type handlers struct {
	store *store.Store
}

func writeError(c *gin.Context, err error) {
	var appErr *store.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Status, gin.H{"error": appErr.Message})
		return
	}
	log.Printf("internal error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
}

func bindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求格式无效"})
		return false
	}
	return true
}

func pathID(c *gin.Context, name string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(name), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的 ID"})
		return 0, false
	}
	return id, true
}

func (h *handlers) listDecks(c *gin.Context) {
	decks, err := h.store.ListDecks(c.Request.Context())
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, decks)
}

func (h *handlers) createDeck(c *gin.Context) {
	var req struct {
		Name string `json:"name"`
	}
	if !bindJSON(c, &req) {
		return
	}
	deck, err := h.store.CreateDeck(c.Request.Context(), req.Name)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, deck)
}

func (h *handlers) renameDeck(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if !bindJSON(c, &req) {
		return
	}
	deck, err := h.store.RenameDeck(c.Request.Context(), id, req.Name)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, deck)
}

func (h *handlers) deleteDeck(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.store.DeleteDeck(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *handlers) listFields(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	fields, err := h.store.ListFields(c.Request.Context(), deckID)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, fields)
}

func (h *handlers) createField(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	var req store.CreateFieldInput
	if !bindJSON(c, &req) {
		return
	}
	field, err := h.store.CreateField(c.Request.Context(), deckID, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, field)
}

func (h *handlers) updateField(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req store.UpdateFieldInput
	if !bindJSON(c, &req) {
		return
	}
	field, err := h.store.UpdateField(c.Request.Context(), id, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, field)
}

func (h *handlers) reorderFields(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	var req struct {
		FieldIDs []int64 `json:"fieldIds"`
	}
	if !bindJSON(c, &req) {
		return
	}
	fields, err := h.store.ReorderFields(c.Request.Context(), deckID, req.FieldIDs)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, fields)
}

func (h *handlers) deleteField(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.store.DeleteField(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *handlers) listWords(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	page := 1
	if raw := c.Query("page"); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": store.InvalidPageMessage})
			return
		}
		page = v
	}
	result, err := h.store.ListWords(c.Request.Context(), deckID, c.Query("q"), c.Query("sort"), page)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *handlers) wordExists(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	exists, err := h.store.WordExists(c.Request.Context(), deckID, c.Query("spelling"))
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"exists": exists})
}

func (h *handlers) getWord(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	word, err := h.store.GetWord(c.Request.Context(), id)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, word)
}

func (h *handlers) createWord(c *gin.Context) {
	deckID, ok := pathID(c, "deckId")
	if !ok {
		return
	}
	var req store.WordInput
	if !bindJSON(c, &req) {
		return
	}
	word, merged, err := h.store.CreateOrMergeWord(c.Request.Context(), deckID, req)
	if err != nil {
		writeError(c, err)
		return
	}
	status := http.StatusCreated
	if merged {
		status = http.StatusOK
	}
	c.JSON(status, gin.H{"word": word, "merged": merged})
}

func (h *handlers) updateWord(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	var req store.WordInput
	if !bindJSON(c, &req) {
		return
	}
	word, err := h.store.UpdateWord(c.Request.Context(), id, req)
	if err != nil {
		writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, word)
}

func (h *handlers) deleteWord(c *gin.Context) {
	id, ok := pathID(c, "id")
	if !ok {
		return
	}
	if err := h.store.DeleteWord(c.Request.Context(), id); err != nil {
		writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
