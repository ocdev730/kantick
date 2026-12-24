package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"task-todo/internal/apperr"
)

// choice is one available option returned with resolution errors.
type choice struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// cliError is the structured error shape shared by every command.
type cliError struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Hint    string   `json:"hint,omitempty"`
	Choices []choice `json:"choices,omitempty"`
	Exit    int      `json:"-"`
}

func (e *cliError) Error() string { return e.Message }

func newErr(code string, exit int, format string, args ...any) *cliError {
	return &cliError{Code: code, Exit: exit, Message: fmt.Sprintf(format, args...)}
}

func usageErr(format string, args ...any) *cliError {
	return newErr("INVALID_ARGUMENT", 1, format, args...)
}

func notFoundErr(format string, args ...any) *cliError {
	return newErr("NOT_FOUND", 2, format, args...)
}

func (e *cliError) withHint(format string, args ...any) *cliError {
	e.Hint = fmt.Sprintf(format, args...)
	return e
}

func (e *cliError) withChoices(cs []choice) *cliError {
	e.Choices = cs
	return e
}

// asCLIError returns the underlying *cliError when err already is one.
func asCLIError(err error) *cliError {
	var ce *cliError
	if errors.As(err, &ce) {
		return ce
	}
	return nil
}

// mapServiceErr converts service/db errors (apperr codes) into CLI errors.
func mapServiceErr(err error) *cliError {
	if err == nil {
		return nil
	}
	var ce *cliError
	if errors.As(err, &ce) {
		return ce
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		code := strings.ToUpper(string(ae.Code))
		exit := 1
		if ae.Code == apperr.CodeNotFound {
			exit = 2
		}
		detail := strings.TrimPrefix(ae.Error(), "apperr:"+string(ae.Code))
		detail = strings.TrimSpace(strings.TrimPrefix(detail, ":"))
		if detail == "" {
			detail = string(ae.Code)
		}
		return &cliError{Code: code, Message: detail, Exit: exit}
	}
	return &cliError{Code: "INTERNAL_ERROR", Exit: 1, Message: err.Error()}
}

// writeError prints an error in JSON (stderr) or human format.
func writeError(w io.Writer, jsonOut bool, err *cliError) {
	if jsonOut {
		payload := map[string]any{
			"ok": false,
			"error": map[string]any{
				"code":    err.Code,
				"message": err.Message,
				"hint":    err.Hint,
				"choices": err.Choices,
			},
		}
		_ = writeJSON(w, payload)
		return
	}
	fmt.Fprintf(w, "Error: %s\n", err.Message)
	if err.Hint != "" {
		fmt.Fprintf(w, "Hint: %s\n", err.Hint)
	}
	if len(err.Choices) > 0 {
		parts := make([]string, len(err.Choices))
		for i, c := range err.Choices {
			parts[i] = fmt.Sprintf("%d %s", c.ID, c.Name)
		}
		fmt.Fprintf(w, "Available: %s\n", strings.Join(parts, ", "))
	}
}

func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}

// writeSuccess emits the JSON success envelope: the payload object with an
// extra "ok": true field.
func writeSuccess(w io.Writer, payload any) error {
	if payload == nil {
		return writeJSON(w, map[string]any{"ok": true})
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		m = map[string]any{"result": payload}
	}
	m["ok"] = true
	return writeJSON(w, m)
}
