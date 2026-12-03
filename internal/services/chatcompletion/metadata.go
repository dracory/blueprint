package chatcompletion

import (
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

// redactSecrets replaces every non-empty secret value in text with the
// redaction placeholder. Error text returned by providers can echo
// credentials back, so nothing reaches debug metadata or logs unredacted.
func redactSecrets(text string, secrets ...string) string {
	for _, secret := range secrets {
		secret = strings.TrimSpace(secret)
		if secret == "" {
			continue
		}
		text = strings.ReplaceAll(text, secret, redactionPlaceholder)
	}
	return text
}
