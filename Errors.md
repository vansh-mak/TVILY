# TVILY Error Log

## Typography panic in `opentype.Face.Glyph`

The original `golang.org/x/image` version had an unimplemented glyph renderer. Rendering a title caused an HTTP panic with `not implemented`. Upgraded `golang.org/x/image` to v0.38.0 and its text dependency to v0.35.0. The project builds successfully.

This file records notable runtime and integration errors encountered during development, what they meant, and the fix or workaround. API keys and other secrets must never be written here.

## OpenRouter image generation: insufficient credits (HTTP 402)

- **Cause:** The OpenRouter account had no purchased credits for the requested image generation.
- **Resolution:** Image generation requires credits or another account/provider with image access. This was an account billing limit, not a TVILY code bug.
- **Status:** Requires an adequately funded OpenRouter account when using a paid image model.

## OpenRouter text model rate limit (HTTP 429)

- **Cause:** The selected free provider/model was rate-limited upstream. Changing the model in `.env` did not take effect when the running process had no `OPENROUTER_TEXT_MODEL` environment variable or had not been restarted/reloaded.
- **Resolution:** Set `OPENROUTER_TEXT_MODEL` in the environment actually used to start TVILY, restart the server, and verify the effective model without printing the API key. If the provider remains rate-limited, wait or select another available model/provider.

## OpenRouter photo analysis errors: empty response and HTTP 502

- **Cause:** Photo analysis depended on a vision-capable model/provider. One model returned no visible content; another provider failed while processing image input (`Failed to apply prompt replacement for mm_items['image'][1]`).
- **Resolution:** The photo-analysis pipeline was removed from the current product flow. TVILY no longer sends uploaded photos to a text model for analysis.

## OpenRouter page-writing response wrapped in Markdown or invalid/incomplete

- **Cause:** The model sometimes returned Markdown fences instead of JSON, an empty response, or page text that exceeded the layout's allowed length.
- **Resolution:** The current page-writing path asks for JSON, extracts the JSON object from the response, validates page count/order and text length against each layout's text area, and allows users to review/edit returned copy. If a model still returns unusable output, retry or choose another text model.

## OpenRouter rejected the request because reasoning was disabled (HTTP 400)

- **Cause:** TVILY sent `reasoning_effort: "none"`, while the selected endpoint required reasoning to be enabled.
- **Resolution:** Removed the `reasoning_effort` field from the OpenRouter text request so the endpoint can use its required default.

## OpenRouter returned empty page text with `finish_reason="length"`

- **Cause:** The model exhausted its completion token budget while reasoning and did not return visible page-writing JSON.
- **Resolution:** Raised the page-writing request budget to at least 4,000 tokens, scaling with page count up to 16,000. If this still happens for a model, choose a model that reliably returns visible output within its limit.

## OpenRouter image generation rejected Flux aspect ratio (HTTP 400)

- **Cause:** The selected Flux provider did not support the requested `4:5` aspect ratio. Its error listed supported ratios including `3:4` and `2:3`.
- **Resolution:** Use an aspect ratio supported by the selected provider or select a model/provider that supports the requested ratio. Confirm the renderer's canvas ratio and image model capability agree.
- **Status:** Provider/model compatibility must be checked if the canvas ratio changes.

## Hugging Face inference returned HTTP 402

- **Cause:** The account had no remaining Inference Provider credits.
- **Resolution:** Hugging Face inference required purchasing credits or a qualifying subscription. The project switched back to OpenRouter for model access.

## Gemini free quota exhausted

- **Cause:** The Gemini free tier quota was exhausted during early caption/background experiments.
- **Resolution:** Gemini was set aside; the project later used OpenRouter for the supported text and image model calls.

## Build warning: Go module cache access denied on Windows

- **Cause:** Go attempted to update a cache under the user's global Go module cache, which was not writable in the development environment.
- **Resolution:** Set `GOCACHE` to a writable project-local directory when building, for example `temp/gocache`. The build completed successfully despite the cache warning.
