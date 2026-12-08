import anthropic

reply = anthropic.Anthropic().messages.create(model="claude-3-haiku-20240307", max_tokens=100, messages=[])
reply = bedrock.converse(modelId="us.anthropic.claude-sonnet-4-20250514-v1:0", messages=[])
