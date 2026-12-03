package chatcompletion

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"project/pkg/agentstore"

	"github.com/dromara/carbon/v2"
)

// redactionPlaceholder replaces secret material in debug metadata.
const redactionPlaceholder = "[redacted]"

// createDebugMetadata builds the v1-compatible debug metadata map. None of
// the inputs may contain secrets; callers are responsible for redacting
// error strings before they reach this function.
func createDebugMetadata(
	requestData map[string]any,
	responseData map[string]any,
	modelInfo map[string]any,
	timestamps map[string]string,
) map[string]any {
	metadata := make(map[string]any)

	if requestData != nil {
		metadata["debug_request"] = requestData
	}
	if responseData != nil {
		metadata["debug_response"] = responseData
	}
	if modelInfo != nil {
		metadata["debug_model"] = modelInfo
	}
	if timestamps != nil {
		metadata["debug_timestamps"] = timestamps
	}

	metadata["debug_created_at"] = carbon.Now(carbon.UTC).ToDateTimeString()

	return metadata
}

// buildRequestData builds the v1 debug_request payload. It deliberately
// contains no provider API key, no MCP headers, and no session material.
func buildRequestData(
	input *CompletionInput,
	cc *completionContext,
	errStr string,
) map[string]any {
	data := map[string]any{
		"messages":      input.Messages,
		"model_id":      cc.model.GetID(),
		"model_name":    cc.model.GetName(),
		"provider_id":   cc.provider.GetID(),
		"provider_name": cc.provider.GetName(),
		"persona_id":    cc.persona.GetID(),
		"persona_name":  cc.persona.GetName(),
		"system_prompt": cc.systemPrompt,
		"user_prompt":   cc.userPrompt,
	}
	if errStr != "" {
		data["error"] = errStr
	}
	return data
}

// buildModelMetadata builds the v1 debug_model payload.
func buildModelMetadata(model agentstore.ModelInterface) map[string]any {
	return map[string]any{
		"id":   model.GetID(),
		"key":  model.GetProviderModelKey(),
		"name": model.GetName(),
	}
}

// timestampsSince builds the v1 debug_timestamps payload for a completed
// request round.
func timestampsSince(requestStart time.Time, requestEnd time.Time) map[string]string {
	return map[string]string{
		"request_start": requestStart.Format(time.RFC3339Nano),
		"request_end":   requestEnd.Format(time.RFC3339Nano),
		"duration_ms":   durationMillis(requestStart, requestEnd),
	}
}

// timestampsStarted builds the timestamps payload for a request that
// failed before the LLM call was made.
func timestampsStarted(requestStart time.Time) map[string]string {
	return map[string]string{
		"request_start": requestStart.Format(time.RFC3339Nano),
	}
}

func durationMillis(start time.Time, end time.Time) string {
	return strconv.FormatInt(end.Sub(start).Milliseconds(), 10)
}

// minSecretLength is the shortest exact secret value scrubbed. Shorter
// values are never real credentials and redacting them would corrupt
// ordinary content, so they are not treated as scrubbable secrets.
const minSecretLength = 4

// secretSet is the per-request collection of known sensitive values that
// must never reach persisted debug metadata, tool feedback, or client
// output even when echoed by the model or an MCP server. It is request
// scoped, never persisted, and grows during the tool loop as additional
// MCP server credentials are resolved.
type secretSet struct {
	values map[string]bool
}

func newSecretSet(values ...string) *secretSet {
	set := &secretSet{values: map[string]bool{}}
	set.add(values...)
	return set
}

// add registers exact secret values. Blank or implausibly short values
// are ignored to protect normal content from corruption.
func (s *secretSet) add(values ...string) {
	if s == nil {
		return
	}
	for _, value := range values {
		if len(strings.TrimSpace(value)) < minSecretLength {
			continue
		}
		s.values[value] = true
		if trimmed := strings.TrimSpace(value); trimmed != value {
			s.values[trimmed] = true
		}
	}
}

// scrub replaces every known secret in text with the redaction
// placeholder, longest values first so overlapping secrets cannot leave
// partial fragments behind.
func (s *secretSet) scrub(text string) string {
	if s == nil || text == "" {
		return text
	}
	secrets := make([]string, 0, len(s.values))
	for value := range s.values {
		secrets = append(secrets, value)
	}
	sort.SliceStable(secrets, func(i, j int) bool { return len(secrets[i]) > len(secrets[j]) })
	for _, secret := range secrets {
		text = strings.ReplaceAll(text, secret, redactionPlaceholder)
	}
	return text
}

// redactSecrets is the stateless convenience form of secretSet scrubbing
// for one-off sanitization.
func redactSecrets(text string, secrets ...string) string {
	return newSecretSet(secrets...).scrub(text)
}
