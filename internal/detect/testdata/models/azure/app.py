from openai import AzureOpenAI

client = AzureOpenAI(azure_endpoint="https://example.invalid", api_version="2024-10-21")
client.chat.completions.create(model="gpt-4o-2024-08-06", messages=[])
client.chat.completions.create(model="gpt-35-turbo", messages=[])
claude = "claude-3-haiku-20240307"
client.chat.completions.create(model="gpt-4", messages=[])
realtime = "gpt-4o-realtime-preview"
