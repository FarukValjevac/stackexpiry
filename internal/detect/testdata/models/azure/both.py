from openai import AzureOpenAI, OpenAI

# Azure has no models with these names, so they are OpenAI's.
openai_only = ["gpt-3.5-turbo", "gpt-5-chat-latest", "codex-mini-latest", "tts-1-hd", "whisper-1", "text-moderation-007"]
shared = ["gpt-4o", "gpt-5-chat"]
