package openai

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/MoeForge/moego/ojson"
	"github.com/gin-gonic/gin"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/clienterror"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/api/handlers"
	"github.com/router-for-me/CLIProxyAPI/v8/sdk/translator"
)

// Decisions handles POST /v1/decisions (OpenAI Decisions API).
//
// A request carries a model, an input (text or user messages with text and
// image parts) and typed questions; the answer lists one typed answer per
// question plus usage. The body is forwarded unchanged to <base-url>/decisions
// of a codex-api-key credential; credentials whose model route declares
// Decisions support (Copilot) serve it natively. ChatGPT OAuth credentials
// are skipped. Decisions never stream.
func (h *OpenAIAPIHandler) Decisions(c *gin.Context) {
	rawJSON, err := handlers.ReadRequestBody(c)
	if err != nil {
		writeDecisionsError(c, clienterror.HTTPStatusFromErrorOr(err, http.StatusBadRequest), fmt.Sprintf("Invalid request: %v", err), "")
		return
	}
	root := ojson.ParseBytes(rawJSON)
	if !ojson.ValidBytes(rawJSON) || !root.IsObject() {
		writeDecisionsError(c, http.StatusBadRequest, "Invalid request: body must be a JSON object", "")
		return
	}

	model := root.Get("model")
	modelName := strings.TrimSpace(model.String())
	if model.Type != ojson.String || modelName == "" {
		writeDecisionsError(c, http.StatusBadRequest, "Missing or invalid required parameter: 'model' must be a non-empty string.", "missing_required_parameter")
		return
	}
	if input := root.Get("input"); input.Type != ojson.String && !input.IsArray() && !input.IsObject() {
		writeDecisionsError(c, http.StatusBadRequest, "Missing or invalid required parameter: 'input' must be text or structured input.", "missing_required_parameter")
		return
	}
	questions := root.Get("questions").Array()
	if len(questions) == 0 || !root.Get("questions").IsArray() {
		writeDecisionsError(c, http.StatusBadRequest, "Missing or invalid required parameter: 'questions' must be a non-empty array.", "missing_required_parameter")
		return
	}
	for _, question := range questions {
		if !question.IsObject() {
			writeDecisionsError(c, http.StatusBadRequest, "Each question must be a JSON object.", "")
			return
		}
	}
	if stream := root.Get("stream"); stream.Exists() && stream.Type != ojson.False {
		writeDecisionsError(c, http.StatusBadRequest, "Streaming is not supported for decisions.", "unsupported_parameter")
		return
	}

	c.Header("Content-Type", "application/json")
	cliCtx, cliCancel := h.GetContextWithCancel(h, c, c.Request.Context())
	stopKeepAlive := h.StartNonStreamingKeepAlive(c, cliCtx)
	resp, upstreamHeaders, errMsg := h.ExecuteWithAuthManager(cliCtx, translator.FormatOpenAIDecisions.String(), modelName, rawJSON, "")
	stopKeepAlive()
	if errMsg != nil {
		h.WriteErrorResponse(c, errMsg)
		cliCancel(errMsg.Error)
		return
	}
	handlers.WriteUpstreamHeaders(c.Writer.Header(), upstreamHeaders)
	_, _ = c.Writer.Write(resp)
	cliCancel()
}

func writeDecisionsError(c *gin.Context, status int, message, code string) {
	c.JSON(status, handlers.ErrorResponse{Error: handlers.ErrorDetail{
		Message: message,
		Type:    "invalid_request_error",
		Code:    code,
	}})
}
