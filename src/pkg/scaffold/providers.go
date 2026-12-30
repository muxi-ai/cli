package scaffold

// LLMProvider represents an LLM provider configuration
type LLMProvider struct {
	Name         string   // Display name
	Vendor       string   // Vendor key for model prefix
	DefaultModel string   // Default model (without vendor prefix)
	KeyPrefix    string   // Expected API key prefix (for validation hint)
	SecretName   string   // Secret name (e.g., OPENAI_API_KEY)
	AltEnvVars   []string // Alternative env var names to check (e.g., GEMINI_API_KEY for Google)
}

// LLMProviders is the list of all supported providers
var LLMProviders = []LLMProvider{
	{Name: "OpenAI", Vendor: "openai", DefaultModel: "gpt-5.4-mini", KeyPrefix: "sk-", SecretName: "OPENAI_API_KEY"},
	{Name: "Anthropic", Vendor: "anthropic", DefaultModel: "claude-sonnet-4-6", KeyPrefix: "sk-ant-", SecretName: "ANTHROPIC_API_KEY"},
	{Name: "Google", Vendor: "google", DefaultModel: "gemini-3.6-flash", KeyPrefix: "", SecretName: "GOOGLE_API_KEY", AltEnvVars: []string{"GEMINI_API_KEY"}},
	{Name: "Mistral", Vendor: "mistral", DefaultModel: "mistral-large-latest", KeyPrefix: "", SecretName: "MISTRAL_API_KEY"},
	{Name: "Groq", Vendor: "groq", DefaultModel: "openai/gpt-oss-120b", KeyPrefix: "gsk_", SecretName: "GROQ_API_KEY"},
	{Name: "xAI", Vendor: "xai", DefaultModel: "grok-4.7", KeyPrefix: "xai-", SecretName: "XAI_API_KEY"},
	{Name: "DeepSeek", Vendor: "deepseek", DefaultModel: "deepseek-flash", KeyPrefix: "sk-", SecretName: "DEEPSEEK_API_KEY"},
	{Name: "Cohere", Vendor: "cohere", DefaultModel: "command-r-plus-08-2024", KeyPrefix: "", SecretName: "COHERE_API_KEY"},
	{Name: "Together", Vendor: "together", DefaultModel: "deepseek-ai/DeepSeek-V4.1-Flash", KeyPrefix: "", SecretName: "TOGETHER_API_KEY"},
	{Name: "Fireworks", Vendor: "fireworks", DefaultModel: "accounts/fireworks/models/deepseek-v4p1-flash", KeyPrefix: "", SecretName: "FIREWORKS_API_KEY"},
	{Name: "Perplexity", Vendor: "perplexity", DefaultModel: "sonar-pro", KeyPrefix: "pplx-", SecretName: "PERPLEXITY_API_KEY"},
	{Name: "OpenRouter", Vendor: "openrouter", DefaultModel: "openai/gpt-5.4", KeyPrefix: "sk-or-", SecretName: "OPENROUTER_API_KEY"},
	{Name: "Moonshot", Vendor: "moonshot", DefaultModel: "kimi-k3", KeyPrefix: "", SecretName: "MOONSHOT_API_KEY"},
	{Name: "Minimax", Vendor: "minimax", DefaultModel: "MiniMax-M4", KeyPrefix: "", SecretName: "MINIMAX_API_KEY"},
	{Name: "GLM", Vendor: "glm", DefaultModel: "glm-5.4", KeyPrefix: "", SecretName: "GLM_API_KEY"},
	{Name: "Vercel AI", Vendor: "vercel", DefaultModel: "openai/gpt-5.4-mini", KeyPrefix: "", SecretName: "VERCEL_API_KEY"},
}

// LocalProvider represents a local LLM provider (Ollama/llama_cpp)
type LocalProvider struct {
	Name       string
	Vendor     string
	DefaultURL string
}

// LocalProviders is the list of local providers
var LocalProviders = []LocalProvider{
	{Name: "Ollama", Vendor: "ollama", DefaultURL: "http://localhost:11434/v1"},
	{Name: "llama_cpp", Vendor: "llama_cpp", DefaultURL: "http://localhost:8080/v1"},
}

// EnterpriseProvider represents an enterprise cloud provider
type EnterpriseProvider struct {
	Name         string
	Vendor       string
	YAMLTemplate string
	NextSteps    []string
}

// EnterpriseProviders is the list of enterprise providers
var EnterpriseProviders = []EnterpriseProvider{
	{
		Name:   "Azure OpenAI",
		Vendor: "azure",
		YAMLTemplate: `# Azure OpenAI - uncomment and configure:
# llm:
#   models:
#     - text: "azure/<deployment-name>"
#
# The endpoint and key are read from a JSON file, see AZURE_OPENAI_CONFIG_PATH:
# {"endpoint": "https://<resource-name>.openai.azure.com", "key1": "<api-key>"}`,
		NextSteps: []string{
			"Edit formation.yaml and uncomment the Azure configuration",
			"Fill in your deployment name",
			"Save your endpoint and API key in a JSON file outside the formation",
			"Set AZURE_OPENAI_CONFIG_PATH to that file where the formation runs",
		},
	},
	{
		Name:   "AWS Bedrock",
		Vendor: "bedrock",
		YAMLTemplate: `# AWS Bedrock - uncomment and configure:
# llm:
#   models:
#     - text: "bedrock/global.anthropic.claude-sonnet-4-6"`,
		NextSteps: []string{
			"Edit formation.yaml and uncomment the Bedrock configuration",
			"Set your model ID or inference profile ID",
			"Set ONELLM_PROVIDERS__BEDROCK__REGION if your region is not us-east-1",
			"Ensure AWS credentials are configured (AWS_ACCESS_KEY_ID, AWS_SECRET_ACCESS_KEY)",
		},
	},
	{
		Name:   "GCP Vertex AI",
		Vendor: "vertexai",
		YAMLTemplate: `# GCP Vertex AI - uncomment and configure:
# llm:
#   models:
#     - text: "vertexai/gemini-3.6-flash"`,
		NextSteps: []string{
			"Edit formation.yaml and uncomment the Vertex AI configuration",
			"Set ONELLM_PROVIDERS__VERTEXAI__LOCATION to global, us or eu (Gemini 3.6 Flash runs only there)",
			"Ensure GOOGLE_APPLICATION_CREDENTIALS points to your service account file",
		},
	},
}
