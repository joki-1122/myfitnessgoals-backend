# Translations

> **Status**: Authoritative reference for translation requirements
>
> **Audience**: All developers and AI assistants working on this codebase

## Rule

Every user-facing string that will be displayed on the client must be translated to **both English and Croatian**.

No exceptions. Do not leave one language for later.

## Croatian Is the Primary Language

MyFitnessGoals is a **Croatian-first product** — most users read the app in Croatian. Treat Croatian as a first-class language, not a translation afterthought.

- **The Croatian (`hr`) string is what most users actually see.** Write it to be **natural to a native speaker** — it should read like a Croatian person wrote it, never a stiff word-for-word machine translation.
- **`en` is the technical fallback only.** In code `defaultLang = "en"` (returned when a key is missing for the requested locale), but English is the *secondary* audience. The quality of the Croatian text matters most.
- **If you are unsure how to translate something — wording, grammar (gender/case agreement), idiom, or the right domain/fitness term — use web search to verify before committing. Do not guess or assume.** A confident-but-wrong Croatian string ships straight to real users.
- Match the tone of existing entries: formal address (Vi-form, e.g. "Nemate", "Dosegnuli ste"), concise, sentence case, correct diacritics (č ć ž š đ), no trailing period.

## Supported Languages

| Code | Language |
|------|----------|
| `hr` | Croatian — **primary product language**, must sound native |
| `en` | English — code-level default/fallback (`defaultLang`) |

## How It Works

Translation file: `myfitnessgoals-api/internal/infrastructure/localization/translations.json`

```json
{
  "en": {
    "my_new_key": "English text here"
  },
  "hr": {
    "my_new_key": "Hrvatski prijevod ovdje"
  }
}
```

Usage in Go:

```go
msg := localization.Translate(lang, "my_new_key")
```

## What Needs Translation

Any string returned to the client that the user will see:

- Validation error messages
- Notification titles and bodies (push, in-app)
- Dashboard labels and descriptions
- Readiness survey labels and score names
- Analytics labels and granularity names
- Training signal titles and detail text
- Any other display text in API responses

## Process

1. Add the key with English text under `"en"`.
2. Add the same key with Croatian text under `"hr"` — in the same commit.
3. Use `localization.Translate(lang, key)` to resolve the string at runtime.

## Checklist

- [ ] New string has an entry under `"en"`
- [ ] Same key has an entry under `"hr"`
- [ ] Code uses `localization.Translate()` instead of hardcoded text
- [ ] Croatian sounds **native** (a native speaker would phrase it this way), not machine-translated
- [ ] Anything you were unsure about was **web-searched and verified**, not guessed
