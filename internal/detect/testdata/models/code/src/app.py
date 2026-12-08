import anthropic, openai

client = anthropic.Anthropic()
reply = client.messages.create(model="claude-3-haiku-20240307", max_tokens=100, messages=[])
summary = openai.OpenAI().responses.create(model='gpt-4o-2024-08-06', input="Say which model, gpt-4, you are")
# a comment about claude-opus-5-5 is not a finding
