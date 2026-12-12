# exercise-template-images

CLI that generates, uploads, and assigns thumbnail images for system exercise templates.

For each matched template it:

1. Calls Google Gemini with a style-reference image as anchor
2. Uploads the result to DigitalOcean Spaces
3. Updates the `image_url` column in `exercise_templates`
4. Deletes the previous Spaces object if one existed

Run from `myfitnessgoals-api/`. It auto-loads `.env`, `cmd/api/.env`, and `myfitnessgoals-api/cmd/api/.env`.

## Required env vars

`GEMINI_API_KEY`, `DB_DIRECT_URL` (or the discrete `DB_HOST/DB_USER/DB_PASSWORD/DB_NAME/DB_PORT/DB_SSLMODE`), `DO_SPACES_ACCESS_KEY`, `DO_SPACES_SECRET_KEY`, `DO_SPACES_BUCKET`, `DO_SPACES_REGION`, `DO_SPACES_ENDPOINT`.

## Examples

```bash
# Dry run — list every system template, no API calls
go run ./cmd/exercise-template-images -all -skip-upload

# Generate one image locally, no uploads or DB writes (good for prompt iteration)
go run ./cmd/exercise-template-images -confirm -names "Bench Press (Barbell)" \
  -skip-upload -save-dir ./test-output

# Fill missing images across the whole library — safe to rerun
go run ./cmd/exercise-template-images -all -confirm -only-missing \
  -delay 30s -timeout 12h

# Force-regenerate specific templates (replaces old Spaces objects)
go run ./cmd/exercise-template-images -confirm \
  -names 'Pull Up,Squat (Barbell)' -delay 30s

# Use a different style reference
go run ./cmd/exercise-template-images ... -reference-image /path/to/other.jpg
```

The default style anchor is [`style-reference.jpg`](style-reference.jpg) in this directory. Replace the file (or pass `-reference-image`) to change the look across new generations.

## Behavior notes

- Per-Gemini-call HTTP timeout is 5 minutes. Transient failures (5xx, 408, 429, network errors, empty-image responses) retry with backoff (5s, 15s, 45s).
- Per-template failures are logged and the run continues; the tool exits non-zero if any failed.
- `-only-missing` skips templates that already have a non-empty `image_url` — use it to resume after a partial run.
- `-delay 30s` keeps throughput around 65 images/hour, comfortably under typical Gemini quotas.
