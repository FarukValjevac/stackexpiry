from anthropic import AnthropicVertex
import vertexai
from vertexai.generative_models import GenerativeModel

claude = AnthropicVertex(region="us-east5", project_id="example-project")
claude.messages.create(model="claude-3-haiku@20240307", max_tokens=100, messages=[])
gemini = GenerativeModel("gemini-2.5-pro")
