// Copyright IBM Corp. 2019, 2026
// SPDX-License-Identifier: MPL-2.0

package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// ExecRemove removes an exec session. If force is true, a session that is
// still running is stopped first.
func (c *API) ExecRemove(ctx context.Context, sessionId string, force bool) error {
	jsonBytes, err := json.Marshal(struct {
		Force bool `json:"Force"`
	}{
		Force: force,
	})
	if err != nil {
		return err
	}

	res, err := c.Post(ctx, fmt.Sprintf("/v1.0.0/libpod/exec/%s/remove", sessionId), bytes.NewBuffer(jsonBytes))
	if err != nil {
		return err
	}

	defer ignoreClose(res.Body)

	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(res.Body)
		return fmt.Errorf("cannot remove exec session, status code: %d: %s", res.StatusCode, body)
	}

	return nil
}
