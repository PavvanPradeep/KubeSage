# fix command

The `fix` command utilizes AI providers to automatically resolve configuration issues found within Kubernetes manifests.

## Usage

```bash
kubesage fix [flags] <file-path>
```

## Description

When executed, the command parses and analyzes the targeted manifest. If issues are detected, it constructs a prompt containing the original YAML alongside the problem report. It then interfaces with an external or local AI model to generate a corrected YAML document based on Kubernetes best practices.

AI models can enhance configurations by replacing deprecated schemas, asserting security best practices, and calculating practical resource limitations without manual intervention.

To operate properly, AI interaction parameters such as `KUBESAGE_AI_PROVIDER` and `KUBESAGE_AI_API_KEY` must be configured beforehand.

## Flags

* `--output <file>`: Spools the output stream to a designated file. If omitted, corrections are emitted straight into the standard output buffer.
* `--diff`: Compares the original input file against the modified AI-corrected output visually using standard differential highlighting.
* `--explain`: Emits a textual explanation detailing the AI logic behind the applied fixes alongside the file.
* `--output-format`, `-o`: Determine the overall output form factor. Acceptable values: `text`, `json`, `yaml`. Default: `text`.
