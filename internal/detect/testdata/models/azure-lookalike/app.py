from azure.storage.blob import BlobServiceClient
from openai import OpenAI

# Files are kept in Azure; OpenAI is called directly.
blobs = BlobServiceClient("https://example.blob.core.windows.net")
OpenAI().responses.create(model="gpt-4o-2024-08-06", input="Hello")
speech = "https://example.cognitiveservices.azure.com/speechtotext"
