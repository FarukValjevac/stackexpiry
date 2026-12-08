import boto3

bedrock = boto3.client("bedrock-runtime")
bedrock.converse(modelId="anthropic.claude-3-haiku-20240307-v1:0", messages=[])
bedrock.converse(modelId="us.anthropic.claude-opus-4-1-20250805-v1:0", messages=[])
bedrock.converse(modelId="meta.llama3-70b-instruct-v1:0", messages=[])
