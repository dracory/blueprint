/* SwiftAI prototype - mock data mirroring the API entities in docs/app-spec.md */
window.MockDB = {
  providers: [
    { id: 'prv_01', name: 'OpenRouter', apiUrl: 'https://openrouter.ai/api/v1', status: 'active', apiKeySet: true, createdAt: '2026-08-01' },
    { id: 'prv_02', name: 'OpenAI', apiUrl: 'https://api.openai.com/v1', status: 'active', apiKeySet: true, createdAt: '2026-08-03' },
    { id: 'prv_03', name: 'Ollama (local)', apiUrl: 'http://localhost:11434/v1', status: 'active', apiKeySet: false, createdAt: '2026-08-10' },
    { id: 'prv_04', name: 'Anthropic', apiUrl: 'https://api.anthropic.com/v1', status: 'inactive', apiKeySet: true, createdAt: '2026-08-15' },
  ],
  models: [
    { id: 'mdl_01', name: 'GPT-4o', providerId: 'prv_02', providerModelKey: 'gpt-4o', status: 'active', inputPrice: 2.5, outputPrice: 10.0, context: 128000 },
    { id: 'mdl_02', name: 'Claude Sonnet 4', providerId: 'prv_01', providerModelKey: 'anthropic/claude-sonnet-4', status: 'active', inputPrice: 3.0, outputPrice: 15.0, context: 200000 },
    { id: 'mdl_03', name: 'Llama 3.3 70B', providerId: 'prv_03', providerModelKey: 'llama3.3:70b', status: 'active', inputPrice: 0, outputPrice: 0, context: 128000 },
    { id: 'mdl_04', name: 'Gemini 2.5 Pro', providerId: 'prv_01', providerModelKey: 'google/gemini-2.5-pro', status: 'draft', inputPrice: 1.25, outputPrice: 10.0, context: 1000000 },
    { id: 'mdl_05', name: 'GPT-4o mini', providerId: 'prv_02', providerModelKey: 'gpt-4o-mini', status: 'active', inputPrice: 0.15, outputPrice: 0.6, context: 128000 },
  ],
  personas: [
    { id: 'agt_01', name: 'Support Agent', status: 'active', modelId: 'mdl_01', promptId: 'prm_01', description: 'Answers customer questions using the knowledge base.', openingMessage: 'Hi! How can I help you today?', mcps: 'mcp_01,mcp_02' },
    { id: 'agt_02', name: 'Blog Writer', status: 'active', modelId: 'mdl_02', promptId: 'prm_02', description: 'Drafts SEO-friendly blog posts in the company voice.', openingMessage: '', mcps: 'mcp_02' },
    { id: 'agt_03', name: 'Code Reviewer', status: 'draft', modelId: 'mdl_03', promptId: '', description: 'Reviews pull requests and suggests improvements.', openingMessage: '', mcps: '' },
    { id: 'agt_04', name: 'Data Analyst', status: 'paused', modelId: 'mdl_05', promptId: 'prm_03', description: 'Summarises metrics and writes SQL on request.', openingMessage: '', mcps: 'mcp_03' },
  ],
  prompts: [
    { id: 'prm_01', name: 'Support system prompt', status: 'active', content: 'You are a friendly support agent. Answer concisely and cite help articles when possible.', createdAt: '2026-08-05' },
    { id: 'prm_02', name: 'Blog writer persona', status: 'active', content: 'You write engaging, well-structured blog posts. Use a confident but approachable tone.', createdAt: '2026-08-06' },
    { id: 'prm_03', name: 'SQL analyst', status: 'draft', content: 'You are a data analyst. Produce correct SQL and explain results in plain English.', createdAt: '2026-08-20' },
  ],
  mcps: [
    { id: 'mcp_01', name: 'ticktick', description: 'Task management tools', transport: 'http', baseUrl: 'https://mcp.ticktick.example.com', enabled: true, apiKeySet: true },
    { id: 'mcp_02', name: 'safebase', description: 'Knowledge base search', transport: 'http', baseUrl: 'https://mcp.safebase.example.com', enabled: true, apiKeySet: false },
    { id: 'mcp_03', name: 'analytics', description: 'Warehouse query tools', transport: 'sse', baseUrl: 'https://mcp.analytics.example.com', enabled: false, apiKeySet: true },
  ],
  mcpTools: [
    { name: 'mcp_01.create_task', description: 'Create a task in TickTick', serverId: 'mcp_01' },
    { name: 'mcp_01.list_tasks', description: 'List open tasks', serverId: 'mcp_01' },
    { name: 'mcp_02.search_docs', description: 'Search the knowledge base', serverId: 'mcp_02' },
    { name: 'mcp_02.get_article', description: 'Fetch a help article by ID', serverId: 'mcp_02' },
    { name: 'mcp_03.run_query', description: 'Run a SQL query', serverId: 'mcp_03' },
  ],
  chats: [
    { id: 'cht_01', title: 'Refund policy question', personaId: 'agt_01', status: 'active', updatedAt: '2026-09-18 14:22', messageCount: 6 },
    { id: 'cht_02', title: 'Q4 launch blog draft', personaId: 'agt_02', status: 'active', updatedAt: '2026-09-17 09:41', messageCount: 12 },
    { id: 'cht_03', title: 'Monthly churn report', personaId: 'agt_04', status: 'archived', updatedAt: '2026-09-10 17:05', messageCount: 9 },
    { id: 'cht_04', title: 'Password reset flow', personaId: 'agt_01', status: 'active', updatedAt: '2026-09-19 08:12', messageCount: 3 },
  ],
  messages: [
    { id: 'msg_01', chatId: 'cht_04', role: 'assistant', content: 'Hi! How can I help you today?', createdAt: '08:10' },
    { id: 'msg_02', chatId: 'cht_04', role: 'user', content: 'A customer says the password reset email never arrived.', createdAt: '08:11' },
    { id: 'msg_03', chatId: 'cht_04', role: 'assistant', content: 'Ask them to check the spam folder first. If it is not there, verify the email address on file, then resend the reset link from the admin panel. Reset links expire after 30 minutes.', createdAt: '08:12' },
  ],
};
