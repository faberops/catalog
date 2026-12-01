# LLM Connector

OpenAI-compatible or Anthropic model endpoint used for investigation, verification and briefs.

- Connector type: `llm`
- Priority: P0
- Capabilities: `read`
- Namespace default: yes

## Compatible backends

- OpenAI-compatible gateways such as LiteLLM, vLLM and Ollama
- Anthropic Messages API with protocol: anthropic

## Install

```bash
faberctl catalog install connectors/llm --source oci://ghcr.io/faberops/catalog:v2 --out-dir ./kubernetes/apps/faber/config
```

Create the credential Secret in the Faber namespace first. The Connector only references it by name and key.

```bash
kubectl -n faber create secret generic faber-llm --from-literal=apiKey=REPLACE_ME
```

## Notes

Set `config.protocol` to `openai` or `anthropic`. The `model`, `fallbackModel` and `verifierModel` keys feed the trust engine, where the verifier model is used for AITL decisions. Keep the API key in the referenced Secret. `kubectl get fconn` lists this endpoint as part of the complete Faber egress inventory.
