# AI 分析功能文档

> 本文档描述 WeLink 的 AI 分析模块，涵盖 LLM 配置、Embedding 向量配置、全量分析、混合检索（RAG）、记忆提炼（mem0 风格）、分析历史持久化及所有相关 API 接口。

## 目录

- [AI 分析概览](#ai-分析概览)
- [LLM 配置](#llm-配置)
- [ChatGPT 订阅登录](#chatgpt-订阅登录)
- [Claude 订阅的 API 额度](#claude-订阅的-api-额度)
- [Google Antigravity 订阅与 Gemini API](#google-antigravity-订阅与-gemini-api)
- [Embedding 配置](#embedding-配置)
- [Gemini OAuth 2.0 授权](#gemini-oauth-20-授权)
- [全量分析模式](#全量分析模式)
- [混合检索模式（RAG）](#混合检索模式rag)
  - [关键词索引（FTS5）](#关键词索引fts5)
  - [语义向量索引](#语义向量索引)
  - [记忆事实提炼（mem0 风格）](#记忆事实提炼mem0-风格)
  - [混合检索流程](#混合检索流程)
  - [完整 Prompt 结构（示例）](#完整-prompt-结构示例)
- [数据流与隐私边界](#数据流与隐私边界)
- [分析历史持久化](#分析历史持久化)
- [API 端点汇总](#api-端点汇总)
## AI 分析概览

WeLink 提供两种 AI 分析模式，适用于不同规模的聊天记录和不同的问题类型：

| 对比项 | 全量分析 | 混合检索（RAG） |
|--------|----------|-----------------|
| 工作方式 | 将指定时间范围内的全部消息直接发给 LLM | 语义向量 + 关键词双路检索，命中片段 + 提炼事实共同注入 LLM |
| 适用场景 | 消息量在模型上下文范围内；需要整体总结或趋势分析 | 消息量极大，或问题针对特定事件/人物特征；需要精准检索 |
| Token 消耗 | 与消息数量正相关，可能触发分段摘要 | 仅发送命中片段及上下文窗口，消耗稳定 |
| 索引要求 | 无需预先建索引 | 使用前需构建 FTS5 + 向量索引（一次性，可重建） |
| 超量处理 | 自动 Map-Reduce 分段摘要 | 不涉及超量（检索结果有上限） |
| 结果可溯源性 | 不显式标注来源 | 展示命中消息片段（含 `is_hit` 标记）和提炼事实 |

两种模式均通过 SSE（Server-Sent Events）流式返回 LLM 的增量响应，前端实时渲染。
## 自定义 Prompt 模板

WeLink 所有 AI 功能的系统提示词（System Prompt）完全透明，用户可以查看和自定义。

### 查看 Prompt

每个 AI 功能旁边都有 **「查看 Prompt」** 按钮，点击展示当前使用的完整 System Prompt，变量已替换为实际值。

### 编辑 Prompt

在 **设置 → Prompt 模板** 中，可以编辑以下功能的 Prompt：

| 模板 ID | 功能 | 说明 |
|---------|------|------|
| `insight_report` | 关系报告 | 分析关系发展阶段、沟通特点 |
| `insight_profile` | 风格画像 | 提炼性格标签、口头禅、聊天习惯 |
| `insight_diary` | AI 日记 | 根据当天记录写第一人称日记 |
| `cross_qa_intent` | 跨联系人问答 · 意图解析 | 解析用户问题为结构化 JSON |
| `cross_qa_answer` | 跨联系人问答 · 汇总回答 | 基于搜索结果生成回答 |
| `group_sim` | AI 群聊模拟 | 模拟群友风格继续聊天 |
| `clone_continue` | AI 对话续写 | 模拟双方继续聊天 |

### 变量

Prompt 中可以使用以下变量，运行时自动替换：

| 变量 | 说明 |
|------|------|
| `{{name}}` | 联系人显示名 |
| `{{today}}` | 当天日期（YYYY-MM-DD） |
| `{{rounds}}` | 对话续写/群聊模拟轮数 |
| `{{my_name}}` | 用户自己的称呼 |

### 恢复默认

编辑页面清空文本框并保存，即恢复为内置默认 Prompt。已自定义的模板会标记紫色「已自定义」标签。

自定义 Prompt 存储在 `preferences.json` 的 `prompt_templates` 字段中。
## LLM 配置

### ChatGPT 订阅登录

本机运行 WeLink 时，可在「设置 → AI 配置 → 分析模型」将提供商选为 **ChatGPT 订阅**，点击 **Continue with ChatGPT**，在 OpenAI 页面登录并允许该应用使用订阅。返回后选择账号可用模型，点击「测试连接」，再保存配置。符合条件的 Plus、Pro 账号可使用此功能，额度和模型以 OpenAI 对账号的实际授权为准；原有 OpenAI API Key 配置仍然独立。

授权采用 OpenAI 的 [Sign in with ChatGPT](https://developers.openai.com/siwc/token-sharing-open-source) 和 Responses API。当前仅支持本机 HTTP 地址（`localhost` / `127.0.0.1`），包括本机 Docker；公开 Demo 和远程网页不能通过此入口授权。当前每个 WeLink 安装保存一个 ChatGPT 账号。Docker 用户需要持久化偏好设置卷才能在容器重建后保留登录状态。

授权文件 `chatgpt-auth.json` 与偏好配置位于同一目录，包含敏感令牌，默认不纳入 WeLink 的配置导出，也不应提交或分享。退出授权会清除本地令牌并尝试通知 OpenAI 撤销；如远端撤销未确认，请在 ChatGPT 设置中检查应用访问权限。

分析时，选定的聊天内容会发送到 OpenAI；授权本身不会让 WeLink 读取 ChatGPT 聊天记录。此接入目前用于文本模型，不为生图、TTS、Embedding 提供订阅授权。可用模型、共享额度及具体限制请参阅 [OpenAI 预览限制](https://developers.openai.com/siwc/token-sharing-open-source/preview-limitations)。

### Claude 订阅的 API 额度

Claude 订阅与 Claude API 是不同服务。Anthropic 当前不允许第三方应用接入 Claude 账号登录、代管订阅令牌并以订阅凭据代用户发起模型请求；WeLink 的 Claude 配置使用官方 API Key。详见 [Anthropic 身份验证说明](https://code.claude.com/docs/en/legal-and-compliance#authentication-and-credential-use)。

符合条件的 Claude Max、Ultra 和 Team 订阅包含可领取的 Claude API 额度。用户可在 Claude 的账单设置中，将订阅与有权限管理的 Claude Console 组织关联，再把该组织的 API Key 填入 WeLink 的 Claude 配置。Pro 订阅不包含该项额度，具体资格、额度、有效期和使用规则以 [Anthropic 官方说明](https://platform.claude.com/docs/en/about-claude/api-credits-for-subscribers)为准。

### Google Antigravity 订阅与 Gemini API

WeLink 可连接用户自行部署的 OpenAI 兼容 Antigravity 网关，使用网关所提供的订阅模型。这是第三方接入，并非 Google 官方支持的功能：Google 的 [Antigravity FAQ](https://antigravity.google/docs/faq) 不支持第三方应用使用 Antigravity 登录或包装 CLI 使用个人订阅额度，可能限制或停用账号；协议、模型和额度也可能发生变化。

1. 自行安装并启动可信的 Antigravity 兼容网关，例如 [Antigravity Manager](https://github.com/lbjlaq/Antigravity-Manager)，在网关中完成账号授权并启用 API 服务。请自行评估网关的安全性和凭证存储方式。
2. 在 WeLink 的「设置 → AI 配置 → 分析模型」选择 **Antigravity 订阅（第三方网关）**，填入网关 API Key、OpenAI 兼容 Base URL 和网关支持的模型名。密钥是网关配置的 API Key，不是 Google 密码或 OAuth 令牌。
3. 本机运行 WeLink 且网关在本机时，地址可参考 `http://127.0.0.1:8045/v1`；WeLink 在 Docker 内而网关在宿主机时，可参考 `http://host.docker.internal:8045/v1`。实际地址、端口和容器网络以网关配置为准。
4. 点击「保存并获取网关模型」可查询网关提供的模型列表，也可以手动填写；再点击「测试连接」。这两个操作会先保存当前模型配置。可用模型、认证和订阅额度取决于网关与 Google，WeLink 本身不管理 Google 登录或令牌。

网关可接触你发送的聊天内容及其上游凭据；分析内容会经过网关再发送到其上游服务。请使用可信网关、妥善保护访问密钥和网络端口，并确认隐私设置。

要在 WeLink 使用 Gemini，可在 Google AI Studio 创建 Gemini API Key，在「设置 → AI 配置 → 分析模型」选择 Gemini 并填写 Key，然后测试并保存。也可以按下文配置 Vertex AI。两者的可用模型、额度和费用以各自的 API 或 Cloud 项目为准，与 Antigravity 个人订阅分别计算。WeLink 原有的 Google OAuth 功能用于 Google API 授权，也不会启用 Antigravity 订阅额度。分析时，选定的聊天内容会发送给 Google。

### 支持的 Provider

默认型号核对日期：**2026-10-20**。仅在模型字段留空时使用新默认值；已经填写的模型名、Base URL 和凭证会继续保留。

| Provider | 说明 | 默认模型 |
|----------|------|---------|
| `deepseek` | DeepSeek | `deepseek-v4-pro` |
| `doubao` | 豆包（火山方舟 Volcengine Ark） | `doubao-seed-2-1-pro-260915` |
| `kimi` | Kimi（月之暗面） | `kimi-k3` |
| `gemini` | Google Gemini（AI Studio） | `gemini-3.8-flash` |
| `antigravity` | Antigravity 订阅（第三方 OpenAI 兼容网关） | 用户填写网关模型名 |
| `vertex` | **Google Vertex AI**（原生） | `google/gemini-3.8-flash` |
| `bedrock` | **AWS Bedrock**（原生） | `anthropic.claude-opus-5-5` |
| `glm` | 智谱 AI | `glm-5.3` |
| `grok` | xAI Grok | `grok-4.7` |
| `minimax` | MiniMax 国际版 | `MiniMax-M3.1-Flash` |
| `minimax-cn` | MiniMax 国内版 | `MiniMax-M3.1-Flash` |
| `openai` | OpenAI | `gpt-6-astra` |
| `claude` | Anthropic Claude（直接 API） | `claude-opus-5-5` |
| `qwen` | 通义千问（DashScope） | `qwen3.8-max` |
| `openrouter` | OpenRouter | `openai/gpt-6-astra` |
| `aimlapi` | AI/ML API（OpenAI 兼容聚合网关） | `deepseek/deepseek-v4-pro` |
| `together` | Together AI | `deepseek-ai/DeepSeek-V4-Pro-0813` |
| `azure` | Azure OpenAI | 用户填写部署名称，无通用默认值 |
| `ollama` | 本地 Ollama | `llama3.3` |
| `custom` | 自定义 OpenAI 兼容接口 | 用户指定 |

::: tip 说明
- 普通云端 Provider 的 Base URL 可留空；Vertex AI、Azure、自定义接口需填写自己的端点
- Claude 使用原生 API（`x-api-key` 鉴权），其他大多数 Provider 均为 OpenAI 兼容格式
- Ollama 本地模式无需 API Key
:::

### 型号与参数更新依据

- [OpenAI 模型及迁移指南](https://developers.openai.com/api/docs/guides/latest-model)：默认 `gpt-6-astra`；保留 Chat Completions 文本对话路径。推理档位支持 low / medium / high / xhigh / max，留空使用模型默认，不代表关闭推理。
- [Claude 当前型号](https://platform.claude.com/docs/en/models/overview)与[思考配置](https://platform.claude.com/docs/en/build-with-claude/thinking)：默认 `claude-opus-5-5`，新版使用 `thinking.type=adaptive` 与 `output_config.effort`，旧模型继续使用 `budget_tokens`。Opus 5.5 始终开启思考。
- [Google Gemini 模型](https://ai.google.dev/gemini-api/docs/models)：Flash 默认升级为 `gemini-3.8-flash`，Vertex 使用 `google/` 前缀和 `global` 端点。
- [DeepSeek](https://api-docs.deepseek.com/quick_start/pricing/)：`deepseek-v4-pro` 仍是当前 Pro 的滚动型号，继续保留。
- [豆包模型发布公告](https://console.volcengine.com/ark/region:cn-beijing/docs/model-release-announcement)、[Kimi K3](https://platform.kimi.com/docs/guide/kimi-k3-quickstart)、[GLM-5.3](https://docs.bigmodel.cn/cn/guide/models/text/glm-5.3)、[Grok](https://docs.x.ai/developers/models)、[MiniMax](https://platform.minimax.io/docs/api-reference/text-openai-api)、[千问](https://help.aliyun.com/zh/model-studio/qwen3-8-max)：使用各平台已列出的正式 API 型号。MiniMax M3.1 Flash 始终思考，可调节强度；推理增量从 `reasoning_content` 单独展示。
- [Together 型号列表](https://docs.together.ai/docs/serverless/models)和 [OpenRouter GPT-6 Astra](https://openrouter.ai/openai/gpt-6-astra)：按托管平台核实完整 Model ID，避免直接套用原厂名称。
- [AI/ML API 模型列表](https://api.aimlapi.com/v1/models?include=all)：默认 `deepseek/deepseek-v4-pro`（`type=openai/chat-completions`，支持流式与推理），其他型号填写列表中的完整 ID（带厂商前缀）。API Key 在 [aimlapi.com/app/keys](https://aimlapi.com/app/keys) 创建。

连接测试使用与实际对话相同的协议、推理档位和 Ollama 设置。Claude/Mantle 走原生 Messages SSE；空响应与流内错误不会再报告连接成功。未核实有合适替代项的平台继续保留已有型号或滚动别名；Ollama 仍由用户安装本地模型。

### Google Vertex AI 配置指南

Vertex AI 是 Google Cloud 的企业级 AI 平台，适合公司已有 GCP 账号或想用 Gemini 模型的用户。WeLink **原生支持** Vertex AI，不需要安装 gcloud CLI 或 GCP SDK。

##### 第一步：创建 GCP 项目（如已有可跳过）

1. 打开 [Google Cloud Console](https://console.cloud.google.com/)
2. 点击左上角项目选择器 → **新建项目**
3. 记住你的 **Project ID**（如 `my-welink-project-123`）

##### 第二步：启用 Vertex AI API

1. 在 GCP Console 搜索栏搜 **Vertex AI API**
2. 点击进入 → **启用**（如果显示"管理"说明已启用）
3. 确保你的账号有 Vertex AI 的使用权限

##### 第三步：创建 Service Account 并下载 JSON

1. 进入 [IAM → 服务账号](https://console.cloud.google.com/iam-admin/serviceaccounts)
2. 点击 **创建服务账号**
3. 名称随便填（如 `welink-vertex`），点下一步
4. 授予角色：搜索并选择 **Vertex AI User**（或 `roles/aiplatform.user`）
5. 完成创建后，点击该服务账号 → **密钥** tab → **添加密钥** → **创建新密钥** → 选 **JSON** → 下载

你会得到一个类似这样的 JSON 文件：
```json
{
  "type": "service_account",
  "project_id": "my-welink-project-123",
  "private_key_id": "abc123...",
  "private_key": "-----BEGIN PRIVATE KEY-----\nMIIE...\n-----END PRIVATE KEY-----\n",
  "client_email": "welink-vertex@my-welink-project-123.iam.gserviceaccount.com",
  "token_uri": "https://oauth2.googleapis.com/token",
  ...
}
```

##### 第四步：在 WeLink 设置中配置

1. 打开 WeLink **设置页** → AI 配置区 → 新建 Profile
2. 填写如下：

| 字段 | 填什么 |
|------|--------|
| **Provider** | 选择 `Google Vertex AI` |
| **Service Account JSON** | 把下载的 JSON 文件内容**全部粘贴**进来 |
| **Base URL** | `https://aiplatform.googleapis.com/v1beta1/projects/my-welink-project-123/locations/global/endpoints/openapi` |
| **Model** | `google/gemini-3.8-flash`（留空也行，会用默认值） |

::: warning Base URL 格式
Base URL 必须包含你的 **Project ID** 和 **Region**，格式为：

```
https://{region}-aiplatform.googleapis.com/v1beta1/projects/{project_id}/locations/{region}/endpoints/openapi
```

Gemini 3.8 Flash 建议使用 `global`：主机名为 `aiplatform.googleapis.com`（不带 `global-` 前缀），路径中填写 `locations/global`。使用其他型号或区域时，按模型支持范围调整，`{project_id}` 替换为你的项目 ID。
:::

3. 点击 **测试连接** 验证
4. 成功后点 **保存**

::: tip 认证原理
WeLink 从 SA JSON 中提取 `private_key` 和 `client_email`，构造 RS256 JWT 签名，向 Google OAuth2 端点换取 access token。Token 会自动缓存，到期前 2 分钟自动刷新。整个过程不需要安装任何 Google 工具。
:::

##### 常见问题

**Q: 报错 "token endpoint 返回 403"**
A: Service Account 缺少权限。去 IAM 页面给该账号加上 `Vertex AI User` 角色。

**Q: 报错 "private_key PEM 解析失败"**
A: 粘贴的 JSON 内容不完整。确保是完整的 JSON（从 `{` 开头到 `}` 结尾），不要多复制或少复制。

**Q: 想用其他区域的 Vertex AI**
A: 修改 Base URL 中的 region 部分。支持的区域列表见 [GCP 文档](https://cloud.google.com/vertex-ai/docs/general/locations)。

---

#### AWS Bedrock 配置指南

AWS Bedrock 是亚马逊云的托管大模型服务，适合公司已有 AWS 账号或想用 Claude / Llama / Mistral 等模型的用户。WeLink **原生支持** Bedrock，不需要安装 AWS CLI 或 SDK。

##### 第一步：开通 Bedrock 模型访问权限

1. 登录 [AWS Console](https://console.aws.amazon.com/)
2. 搜索并进入 **Amazon Bedrock**
3. 左侧菜单 → **Model access** → 点击 **Manage model access**
4. 勾选你想用的模型（如 Claude 3.5 Sonnet），点 **Save changes**
5. 等待状态变为 **Access granted**（通常几分钟内）

::: warning 注意区域
不同区域支持的模型不同。推荐使用 **us-east-1**（弗吉尼亚）或 **us-west-2**（俄勒冈），这两个区域模型最全。
:::

##### 第二步：创建 IAM 用户并获取凭证

1. 进入 [IAM → 用户](https://console.aws.amazon.com/iam/home#/users)
2. **创建用户** → 用户名随便填（如 `welink-bedrock`）
3. 权限：选择 **直接附加策略** → 搜索 `AmazonBedrockFullAccess` → 勾选
4. 创建完成后，进入该用户 → **安全凭证** tab → **创建访问密钥**
5. 选择 **第三方服务** → 下一步 → 创建
6. 记下 **Access Key ID** 和 **Secret Access Key**（Secret 只显示一次！）

##### 第三步：在 WeLink 设置中配置

1. 打开 WeLink **设置页** → AI 配置区 → 新建 Profile
2. 填写如下：

| 字段 | 填什么 |
|------|--------|
| **Provider** | 选择 `AWS Bedrock` |
| **API Key** | `AKIA...:wJalr...`（格式：`AccessKeyId:SecretAccessKey`，中间用英文冒号分隔） |
| **Base URL** | `https://bedrock-mantle.us-east-1.api.aws/anthropic`（默认可留空，其他区域按开通情况调整） |
| **Model** | `anthropic.claude-opus-5-5`（或其他已开通的模型 ID） |

::: tip API Key 格式
WeLink 的 Bedrock 实现把 Access Key 和 Secret Key 合并成一个字符串，用 **英文冒号 `:`** 分隔：

```
AKIAIOSFODNN7EXAMPLE:wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
```

这样不需要额外的输入框，和其他 provider 的 API Key 字段保持一致。
:::

3. 点击 **测试连接** 验证
4. 成功后点 **保存**

##### 常见 Model ID

Opus 4.7 及更新型号通过 [Mantle Messages API](https://platform.claude.com/docs/en/build-with-claude/claude-in-amazon-bedrock) 调用，使用 `anthropic.claude-*` 型号和 `bedrock-mantle` 区域地址；请求使用 SigV4 `bedrock-mantle` 服务签名。旧版 Runtime 仍可显式填写 `https://bedrock-runtime.{region}.amazonaws.com`，配合原有模型或该区域的 inference profile ID（必须填写，不推断跨区域路由）；不要混用两套端点与 ID。已有配置不会自动改写，迁移时需同时调整模型和端点。IAM 需具备所选 Mantle 模型的访问权限。

| 模型 | Model ID |
|------|---------|
| Claude Opus 5.5（Mantle，默认） | `anthropic.claude-opus-5-5` |
| Claude Opus 4.8（Mantle） | `anthropic.claude-opus-4-8` |
| Claude Sonnet 4.6 | `us.anthropic.claude-sonnet-4-6` |
| Claude 3.5 Sonnet | `anthropic.claude-3-5-sonnet-20241022-v2:0` |
| Claude 3.5 Haiku | `anthropic.claude-3-5-haiku-20241022-v1:0` |
| Llama 3.1 70B | `meta.llama3-1-70b-instruct-v1:0` |
| Mistral Large | `mistral.mistral-large-2407-v1:0` |

完整模型列表见 [AWS Bedrock 文档](https://docs.aws.amazon.com/bedrock/latest/userguide/models-supported.html)。

##### 常见问题

**Q: 报错 "AWS 凭证格式错误"**
A: API Key 字段需要用英文冒号分隔 Access Key 和 Secret Key。确保格式是 `AKIA...:wJalr...`。

**Q: 报错 "Bedrock API 错误 403"**
A: 可能原因：
- IAM 用户缺少 `AmazonBedrockFullAccess` 权限
- 该模型在你选择的区域未开通（去 Bedrock Console 的 Model access 检查）
- 该模型需要额外申请（如某些 Claude 模型需要 Anthropic 审批）

**Q: 报错 "Bedrock API 错误 404"**
A: Model ID 错误，或该模型在你的区域不可用。确认 Base URL 的区域和 Model ID 匹配。

**Q: 想用不同区域**
A: 修改 Base URL 中的区域部分（如 `us-west-2`、`eu-west-1` 等）。同时确保该区域已开通对应模型。

**Q: 流式响应为什么不是逐字输出？**
A: 当前 Bedrock 实现使用**非流式 Converse API**（整段返回后一次推送），因为 AWS event-stream 二进制格式解析复杂。对于普通对话分析和 Skill 炼化完全够用，体验上是"等一会儿然后整段出现"。

### 配置存储

所有 LLM 配置持久化在 `preferences.json` 中（路径见[分析历史持久化](#分析历史持久化)）：

```json
{
  "llm_provider": "deepseek",
  "llm_api_key": "sk-xxxx",
  "llm_base_url": "",
  "llm_model": "",
  "gemini_client_id": "",
  "gemini_client_secret": "",
  "ai_analysis_db_path": ""
}
```

`llm_base_url` 和 `llm_model` 留空时使用对应 provider 的默认值。

### 配置接口

**`PUT /api/preferences/llm`**

保存 LLM 相关配置。若 `ai_analysis_db_path` 发生变更，后端自动重新初始化 AI 数据库。

```json
{
  "llm_provider":         "deepseek",
  "llm_api_key":          "sk-xxxx",
  "llm_base_url":         "",
  "llm_model":            "",
  "gemini_client_id":     "",
  "gemini_client_secret": "",
  "ai_analysis_db_path":  "",
  "mem_llm_base_url":     "",
  "mem_llm_model":        ""
}
```

**响应**

```json
{ "ok": true }
```

| 字段 | 说明 |
|------|------|
| `llm_provider` | 选择的 provider（见上表） |
| `llm_api_key` | API Key（Ollama 可留空） |
| `llm_base_url` | 自定义 Base URL（留空使用默认值） |
| `llm_model` | 模型名称（留空使用默认值） |
| `gemini_client_id` | Gemini OAuth Client ID（可选） |
| `gemini_client_secret` | Gemini OAuth Client Secret（可选） |
| `ai_analysis_db_path` | AI 分析数据库自定义路径（留空与 preferences.json 同目录） |
| `mem_llm_base_url` | 记忆提炼专用本地模型地址（留空则复用主 LLM，见下文） |
| `mem_llm_model` | 记忆提炼专用模型名（留空则复用主 LLM） |

**`POST /api/ai/llm/test`** — 测试主 LLM 连接是否正常（会先使用当前保存的配置发送 "Hi"）

```json
{ "ok": true, "provider": "deepseek", "model": "deepseek-v4-pro" }
```

**`POST /api/ai/mem/test`** — 测试记忆提炼模型连接是否正常

```json
{ "ok": true, "provider": "ollama", "model": "qwen2.5:7b" }
```
## Embedding 配置

语义向量索引和记忆提炼依赖 Embedding 模型将文本转换为向量。WeLink 支持本地和云端两种方案。

> **推荐方案**：使用本地 Ollama 运行 `nomic-embed-text`，免费、离线、隐私安全。
> 详细安装步骤见 [Ollama 配置指南](/ollama-setup)。

### 支持的 Embedding Provider

| Provider | 说明 | 默认模型 | 默认维度 |
|----------|------|---------|---------|
| `ollama` | 本地 Ollama（**推荐**，免费离线） | `nomic-embed-text` | 768 |
| `openai` | OpenAI 云端 API | `text-embedding-3-small` | 1536 |
| `jina` | Jina AI 云端 API | `jina-embeddings-v3` | 1024 |
| `custom` | 自定义 OpenAI 兼容接口 | 用户指定 | 用户指定 |

### 配置存储

Embedding 配置与 LLM 配置共同持久化在 `preferences.json` 中：

```json
{
  "embedding_provider": "ollama",
  "embedding_api_key":  "",
  "embedding_base_url": "",
  "embedding_model":    "",
  "embedding_dims":     0
}
```

`embedding_base_url`、`embedding_model`、`embedding_dims` 留空时使用对应 provider 的默认值。

### 配置接口

`PUT /api/preferences/llm` 同时负责保存 LLM 和 Embedding 配置，两个区块相互独立、互不覆盖：

```json
{
  "embedding_provider": "ollama",
  "embedding_api_key":  "",
  "embedding_base_url": "",
  "embedding_model":    "nomic-embed-text"
}
```

**`POST /api/ai/vec/test-embedding`** — 测试 Embedding 连接是否正常

```json
{ "ok": true, "provider": "ollama", "model": "nomic-embed-text" }
```

若连接失败，返回：
```json
{ "error": "Ollama embedding 错误 404：..." }
```

> 三个配置区块均有「测试连接」按钮，点击后先保存当前填写的配置，再发一次测试请求，成功时显示实际生效的 provider 和 model 名称。
## Gemini OAuth 2.0 授权

Gemini provider 支持两种鉴权方式，二选一：

1. **API Key**：在设置中直接填写 Gemini API Key。
2. **Google OAuth 2.0**：通过标准 OAuth 流程授权，无需手动管理 API Key，Token 到期自动刷新。

这两种方式均使用 Google API 的权限和额度，不使用 Antigravity 或 Google AI 个人订阅额度。

### 授权流程

```
前端                    后端                         Google
  │                      │                              │
  ├─ GET /api/auth/gemini/url ──────────────────────────►│
  │◄──────── {"url": "https://accounts.google.com/..."} │
  │                      │                              │
  ├── 打开浏览器 ──────────────────────────────────────►│
  │                      │          用户完成授权         │
  │                      │◄─── GET /api/auth/gemini/callback?code=xxx ──
  │                      │                              │
  │                      ├─ 用 code 换 access_token ──►│
  │                      │◄──── tokens ────────────────│
  │                      │                              │
  │                      ├─ 保存到 preferences.json     │
  │◄─ 前端轮询 GET /api/auth/gemini/status ─────────────│
```

### Token 自动刷新

当 `access_token` 距离过期不足 60 秒时，后端在每次调用 LLM 前自动使用 `refresh_token` 换取新 Token 并写回 `preferences.json`，无需用户干预。

### 授权相关接口

**`GET /api/auth/gemini/url`** — 获取 Google 授权链接

```json
{ "url": "https://accounts.google.com/o/oauth2/v2/auth?..." }
```

**`GET /api/auth/gemini/callback`** — Google 回调（浏览器自动跳转）

授权成功后展示成功页面并自动关闭（3 秒后）；授权失败展示错误原因。

**`GET /api/auth/gemini/status`** — 查询授权状态

```json
{ "authorized": true }
```

**`DELETE /api/auth/gemini`** — 撤销授权

清除 `access_token`、`refresh_token` 和 `token_expiry`。

```json
{ "ok": true }
```
## 全量分析模式

### 工作流程

1. 前端选择目标联系人/群聊和时间范围，根据消息数量估算 Token 用量。
2. 前端对聊天内容进行隐私脱敏处理后，通过对话消息列表发送至 `POST /api/ai/analyze`。
3. 后端直接将消息转发给 LLM，以 SSE 流式返回增量结果。

AI 首页和联系人／群聊的全量分析会为发送的消息编号；回答标注有效编号时，可展开原文并打开上下文。分段摘要时最终模型只收到摘要，因此不提供原文编号引用。引用只能帮助核对，不能保证模型结论正确；被引用的原文会随对话保存在本机 AI 历史中。

AI 首页的发送预览还支持选择第二个模型进行对比：确认后两个模型各收到相同的提示词、问题与历史，可能分别计费；对比结果不会保存。分享 AI 分析时可以编辑问题和回答、选择隐藏标题姓名、头像及生成时间，并检查生成的图片后再下载。正文中的隐私内容需自行修改。

### Token 估算

前端预估公式：

```
estimated_tokens = msgCount × 15 + 500
```

已核实型号按实际窗口的 80% 估计；下表为当前默认型号。显式填写其他型号时继续使用保守的 Provider 估计，本地及自定义接口不会套用云端大窗口：

| Provider | 模型上限 | 80% 保守限制 |
|----------|---------|-------------|
| deepseek | 1,000,000 | 800,000 |
| doubao（保守估计） | 256,000 | 204,800 |
| kimi | 1,000,000 | 800,000 |
| gemini / vertex | 1,048,576 | 838,861 |
| glm | 1,000,000 | 800,000 |
| grok | 500,000 | 400,000 |
| openai / openrouter | 1,050,000 | 840,000 |
| claude / bedrock Mantle | 1,000,000 | 800,000 |
| minimax / minimax-cn / qwen | 1,000,000 | 800,000 |
| together | 1,048,576 | 838,861 |
| aimlapi | 1,000,000 | 800,000 |
| ollama / custom | 8,000 | 6,400 |

估算超出上限时，前端展示"将自动分段摘要"提示，用户可提前缩短时间范围。

### 超量自动 Map-Reduce 分段摘要

当消息 Token 数超过 provider 上限时，前端自动切换为分段摘要策略：

```
CHUNK_SIZE = max(150, floor(limit × 0.4 / 15))
```

流程：

1. 将消息按 `CHUNK_SIZE` 切分为若干块。
2. 对每块调用 `POST /api/ai/complete`（非流式），获取该块的摘要。
3. 将所有块的摘要合并，连同用户问题一起调用 `POST /api/ai/analyze`（SSE 流式），得到最终答案。

前端通过 `chunkProgress: { current, total }` 状态展示分段进度。

### 隐私脱敏

在发送给 LLM 之前，前端对聊天文本进行以下替换（均在客户端完成，原文不离开浏览器）：

| 数据类型 | 匹配规则 | 替换为 |
|---------|---------|--------|
| 大陆手机号 | `1[3-9]XXXXXXXXX`（11 位） | `[手机号]` |
| 18 位居民身份证 | 标准格式，含末位 X | `[身份证]` |
| 15 位旧身份证 | 15 位纯数字 | `[身份证]` |
| 电子邮箱 | 标准邮箱格式 | `[邮箱]` |
| 银行卡/账号 | 16–19 位连续数字 | `[卡号]` |
| 联系人姓名 | 私聊中显示名（≥2 字）精确匹配 | `[联系人]` |

> 群聊中成员名过多，不做名称替换。

### 分析接口

**`POST /api/ai/analyze`** — 全量分析（SSE 流式）

```json
{
  "username": "wxid_abc123",
  "is_group": false,
  "from": 1672531200,
  "to":   1704067200,
  "messages": [
    { "role": "system",    "content": "系统提示（含聊天记录文本）" },
    { "role": "user",      "content": "请分析我们的聊天关系" }
  ]
}
```

**响应（SSE 流）**

```
data: {"delta":"根据"}

data: {"delta":"聊天记录"}

data: {"done":true}
```

每个 SSE 事件的 JSON 结构：

| 字段 | 说明 |
|------|------|
| `delta` | 本次增量文本 |
| `done` | `true` 表示流结束 |
| `error` | 错误信息（仅出错时出现） |

**`POST /api/ai/complete`** — 非流式单次补全（分段摘要用）

```json
{
  "messages": [
    { "role": "user", "content": "请用 200 字摘要以下聊天记录：\n..." }
  ]
}
```

**响应**

```json
{ "content": "摘要文本..." }
```
## 混合检索模式（RAG）

混合检索模式由三层索引构成，相互补充，显著提升对自然语言问题的理解和回答准确度：

```
用户问题
    │
    ├─ 查询改写（LLM）────► 关键词索引（FTS5）────┐
    │                                              ├─ 合并去重 → 注入 LLM
    └─────────────────────► 语义向量索引 ──────────┘
                                                   + 记忆事实（LLM 提炼）
```

所有索引存储在 `ai_analysis.db`（与对话历史共用同一 SQLite 文件）。

### Key 命名规则

```
私聊：contact:{username}
群聊：group:{username}
```

示例：`contact:wxid_abc123`、`group:12345678@chatroom`
### 关键词索引（FTS5）

基于 SQLite FTS5 的全文检索，适合精确关键词匹配。

**表结构**

```sql
CREATE VIRTUAL TABLE IF NOT EXISTS msg_fts USING fts5(
    content,                  -- 消息文本（索引列）
    sender      UNINDEXED,
    datetime    UNINDEXED,
    contact_key UNINDEXED,
    seq         UNINDEXED,    -- 消息序号（用于窗口扩展）
    tokenize = 'trigram'
);
```

**构建索引**

**`POST /api/ai/rag/build-index`** — 构建或重建 FTS5 索引（SSE 进度流）

```json
{ "key": "contact:wxid_abc123", "username": "wxid_abc123", "is_group": false }
```

**SSE 进度事件**

```
data: {"step":"loading"}
data: {"step":"indexing","current":500,"total":12500}
data: {"step":"done","total":12500,"done":true}
```

**`GET /api/ai/rag/index-status?key=contact:wxid_abc123`** — 查询状态

```json
{ "built": true, "msg_count": 12500, "built_at": 1748131200 }
```

**查询词处理（`prepareFTSQuery`）**

对自然语言问句提取检索词：按虚词切分后，≥ 3 字段进入 FTS5 MATCH，= 2 字段进入 LIKE 兜底，1 字忽略。

| 原始问句 | FTS5 查询 |
|---------|----------|
| `她的工作地点是哪里` | `"工作地点"` |
| `情感升温降温的转折点` | `"情感升温 OR 降温 OR 转折点"` |

命中后扩展 ±5 条上下文窗口，相邻区间自动合并。
### 语义向量索引

基于 Embedding 模型的余弦相似度检索，弥补关键词检索的语义盲区（如"爱好"↔"喜欢"、"工作"↔"职业"）。

> **依赖**：需要先完成 [Embedding 配置](#embedding-配置)。本地推荐使用 Ollama + `nomic-embed-text`，参见 [Ollama 配置指南](/ollama-setup)。

**表结构**

```sql
CREATE TABLE IF NOT EXISTS vec_messages (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    contact_key TEXT    NOT NULL,
    seq         INTEGER NOT NULL,
    datetime    TEXT    NOT NULL,
    sender      TEXT    NOT NULL,
    content     TEXT    NOT NULL,
    embedding   BLOB    NOT NULL  -- little-endian float32 向量
);
```

**构建索引（后台运行）**

**`POST /api/ai/vec/build-index`** — 启动后台构建，立即返回

```json
{ "key": "contact:wxid_abc123", "username": "wxid_abc123", "is_group": false }
```

**`GET /api/ai/vec/build-progress?key=contact:wxid_abc123`** — 轮询进度

```json
{
  "running":    true,
  "step":       "embedding",
  "current":    2000,
  "total":      12500,
  "done":       false,
  "fact_count": 0
}
```

| `step` 值 | 含义 |
|-----------|------|
| `loading` | 正在加载消息 |
| `embedding` | 批量向量化中（`current`/`total` 表示进度） |
| `extracting` | 调用 LLM 提炼记忆事实中 |
| `done` | 完成（`fact_count` 为提炼的事实数） |
| `error` | 出错（`error` 字段含错误描述） |

**`GET /api/ai/vec/index-status?key=contact:wxid_abc123`** — 查询状态

```json
{ "built": true, "msg_count": 12500, "built_at": 1748131200, "model": "nomic-embed-text", "dims": 768 }
```

**技术细节**

- 每条消息向量化前截断至 400 个 Unicode 字符，避免超出 Embedding 模型上下文长度
- 大群聊分块加载（5000 条/批），峰值内存 ≤ 30 MB（1536 维）或 ≤ 15 MB（768 维）
- 检索时取 top-20，再扩展 ±3 条上下文窗口
### 记忆事实提炼（mem0 风格）

> **无需安装任何额外服务。** 这是 WeLink 内置的功能，参考 [mem0](https://github.com/mem0ai/mem0) 的思路自行实现，数据存在本地 SQLite 中。

#### 触发方式

有两种触发方式：

1. **自动触发**：点击「构建」语义向量索引后，后台自动依次执行 embedding → 提炼事实，无需额外操作。
2. **独立触发**：语义向量索引已建立后，可在 AI 分析面板的「记忆事实」卡片中单独点击「提炼」或「重新提炼」按钮，不需要重建整个向量索引。

**前提条件**：
- 已在设置中配置 **Embedding**（提供向量化能力）
- 已在设置中配置 **LLM**（提供事实提炼能力）

若未配置 LLM，embedding 步骤正常完成，仅跳过提炼，不影响语义检索。

构建完成后，AI 分析面板显示已提炼的事实数量，点击可展开查看全部事实；之后每次对话时自动检索相关事实注入上下文。

#### 隐私隔离设计

提炼事实时，后端通过 `memLLMPrefs()` 决定使用哪个模型：

```
是否配置了专用本地模型（mem_llm_base_url / mem_llm_model）？
    ├── 是 → 强制使用 provider=ollama，APIKey=""，走配置的本地地址和模型
    │         原始聊天内容仅发给本地模型，不经过主 LLM（云端）
    └── 否 → 直接复用主 LLM 配置
```

若希望保护原始聊天内容的隐私，可在设置中配置「记忆提炼模型（本地专用）」，填写 Ollama 的 Base URL 和模型名。
留空时，提炼任务与主 LLM 共用同一模型（适合主 LLM 本身也是本地 Ollama 的场景，或用户对隐私无顾虑时）。

#### 工作流程

```
消息（每 80 条一批）
    │
    ▼ 拼成纯文本 prompt，调用 LLM 提炼
["对方喜欢爬山", "对方在北京工作", "对方有一只猫叫花花"]
    │
    ▼ 每条事实单独 Embedding 向量化
    │
    ▼ 存入 mem_facts 表（fact + embedding）
    │
    ▼ 对话时：用问题向量检索 top-10 相关事实
    │         以「已知事实」section 注入 system prompt
```

LLM 提炼时使用的 prompt（每 80 条一批）：

```
从以下聊天记录中提取关键事实，以JSON数组格式输出。
规则：
1. 每条事实是一句完整的中文陈述
2. 只提取有价值的信息：喜好、经历、观点、习惯、工作、地点、人际关系等
3. 忽略寒暄、日常问候、无意义闲聊
4. 用【对方】指代聊天对象
5. 只输出JSON数组，不加任何解释
6. 如果没有有价值的事实，输出：[]
```

返回的 JSON 数组（如 `["对方喜欢爬山", "对方在北京工作"]`）中每条事实再做 embedding 存库，之后对话时语义检索召回。

#### 表结构

```sql
CREATE TABLE IF NOT EXISTS mem_facts (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    contact_key TEXT    NOT NULL,
    fact        TEXT    NOT NULL,     -- 提炼出的事实陈述
    source_from INTEGER NOT NULL,     -- 来源消息序号范围（起）
    source_to   INTEGER NOT NULL,     -- 来源消息序号范围（止）
    embedding   BLOB    NOT NULL
);
```

#### 对 LLM 的要求

| 模型规格 | 中文提炼效果 |
|---------|------------|
| 云端模型（DeepSeek、Kimi 等） | 优秀，推荐 |
| Ollama `qwen2.5:7b` | 良好，首选本地方案 |
| Ollama `qwen2.5:3b` | 一般，偶有格式错误（自动跳过） |
| 1B 以下模型 | 不推荐，结构化输出能力不足 |

若未配置 LLM，提炼步骤自动跳过，不影响向量索引主流程。

#### 记忆事实相关接口

**`GET /api/ai/mem/status?key=contact:wxid_abc123`** — 查询已提炼事实数量

```json
{ "fact_count": 87 }
```

**`GET /api/ai/mem/facts?key=contact:wxid_abc123`** — 获取所有事实列表

```json
{
  "facts": [
    { "id": 1, "fact": "对方喜欢爬山，基本每月一次", "source_from": 0, "source_to": 79 },
    { "id": 2, "fact": "对方在北京工作", "source_from": 0, "source_to": 79 }
  ]
}
```

**`POST /api/ai/mem/build?key=contact:wxid_abc123`** — 独立触发记忆事实提炼（无需重建向量索引）

复用向量索引已有的消息数据，仅执行 LLM 提炼 + Embedding 存库步骤。
进度通过 `GET /api/ai/vec/build-progress` 轮询（step = `extracting` → `done`）。

```json
{ "started": true }
```

若向量索引为空（尚未构建），返回 `error: "语义向量索引为空，请先构建索引"`。

#### 注入效果示例

用户问"她的爱好是什么"时，LLM 收到的上下文（简化）：

```
【关于对方的已知事实（由 AI 从历史聊天中提炼）】
- 对方喜欢爬山，基本每月一次
- 对方养了一只猫叫花花
- 对方喜欢看推理小说

【检索到的相关聊天片段】
[2024-03-01] 对方：周末去爬香山了，累死了
...
```
### 混合检索流程

**`POST /api/ai/rag`** — 混合检索并流式回答（SSE）

```json
{
  "key":          "contact:wxid_abc123",
  "messages":     [{ "role": "user", "content": "她的爱好是什么？" }],
  "search_query": ""
}
```

内部流程：

1. **查询改写**：调用 LLM 将自然语言问题展开为检索关键词（如"爱好"→"喜欢 兴趣 hobby 爬山 运动"）
2. **向量检索**：用原始问题 embedding 做余弦相似度搜索（top-20）
3. **关键词检索**：用改写后的关键词做 FTS5 MATCH（top-20）
4. **记忆检索**：用原始问题从 `mem_facts` 检索相关事实（top-10）
5. **合并**：向量 + FTS5 结果按 seq 去重合并，任一来源命中均标记 `is_hit`
6. **注入 LLM**：检索片段 + 记忆事实共同注入 system prompt，流式返回回答

**SSE 响应**

第一个事件携带 RAG 元数据：

```
data: {"rag_meta":{"hits":8,"retrieved":52,"messages":[...]}}
```

后续为 LLM 增量文本：

```
data: {"delta":"根据检索到的聊天记录，她喜欢爬山，"}
data: {"delta":"基本每个月都会去一次。"}
data: {"done":true}
```

**`rag_meta.messages` 中每条消息结构**

```json
{
  "datetime": "2024-03-15 14:30:00",
  "sender":   "对方",
  "content":  "周末去爬香山了，累死了",
  "is_hit":   true
}
```

| 字段 | 说明 |
|------|------|
| `is_hit` | `true` = 直接命中；`false` = 上下文窗口扩展补入 |

> 若所有索引均无匹配内容，接口返回提示文本后结束流，建议切换全量分析模式。
### 完整 Prompt 结构（示例）

以用户问「我和他关系怎么样？」、已提炼 38 条事实、检索到 52 条相关片段为例，后端构建的完整 LLM 请求如下。

#### 第一次 LLM 调用：查询改写（非流式）

```
System: 你是一个检索关键词提取助手，输出结果只包含空格分隔的关键词，不含任何其他内容。

User:   将下面的问题转化为聊天记录检索关键词，输出5-10个空格分隔的词，
        只输出关键词，不要任何解释或标点：
        我和他关系怎么样？
```

LLM 返回示例：`关系 感情 交流 熟悉 互动 沟通`

> 这次调用只发送用户的问句（约 20–50 字），**不包含任何聊天记录**。
> 若调用失败，后端自动降级：直接用原始问句作为检索词，流程继续。

#### 第二次 LLM 调用：生成回答（流式）

```
System: 你是一个聊天记录分析助手。以下是从聊天记录中混合检索（语义向量 + 关键词）到
        的相关片段（命中 8 条，含上下文共 52 条）：

        [2024-03-01 10:23] 厄德高：最近怎么样
        [2024-03-01 10:25] 我：还行，你呢
        [2024-03-01 10:26] 厄德高：最近有点忙，北京这边项目压力大
        ……（约 50 条检索片段，非全量聊天记录）

        【关于对方的已知事实（由 AI 从历史聊天中提炼）】
        - 对方在北京工作
        - 对方喜欢爬山
        - 对方和弟弟关系好
        - 对方在广州有亲戚
        ……（从 38 条事实中语义匹配召回的 top-10 相关条目）

        请根据以上内容回答用户问题，分析时请客观有洞察力，用中文回答。

User:   我和他关系怎么样？
```

> **关键点：**
> - 发给 LLM 的聊天片段来自双路检索（向量 + 关键词），**不是全量聊天记录**，通常只有几十条。
> - 记忆事实部分最多注入 top-10 条（按语义相关性从已提炼事实中选取），**不是全部事实**。
> - 多轮对话时，历史问答也会追加在 User/Assistant 位置之后，模型具备上下文感知。
## 数据流与隐私边界

### 混合检索模式下的两次 LLM 调用

| 调用 | 目的 | 发给 LLM 的内容 | 含原始聊天？ |
|------|------|----------------|------------|
| 第 1 次（非流式） | 查询改写，提取检索关键词 | 用户问句（约 20–50 字） | ❌ 不含 |
| 第 2 次（流式） | 生成回答 | 检索到的相关片段（约几十条）+ 相关记忆事实（top-10） | ✅ 含（部分） |

### 全量分析模式

发给 LLM 的内容为**指定时间范围内的全部聊天记录**（经前端隐私脱敏处理后）加上用户问题。当消息量超出模型上下文上限时，自动进行 Map-Reduce 分段摘要——每一段同样包含该段的完整内容。

### 记忆提炼

提炼阶段，**全量原始聊天记录**会被分批（每 80 条一批）发给提炼模型。这是所有操作中外发聊天内容量最大的环节。

通过「记忆提炼模型」专项配置，可将提炼流量路由到本地 Ollama，与主 LLM 完全隔离：

```
mem_llm_base_url / mem_llm_model 均留空？
    ├── 是 → 复用主 LLM（云端大模型会收到全量聊天记录）
    └── 否 → 强制使用本地 Ollama（原始聊天内容不出本机）
```

**推荐组合**：提炼用本地 Ollama（如 `qwen2.5:7b`）+ 日常对话用云端大模型。
这样提炼时数据留本地，日常提问时 LLM 只收到检索片段，兼顾隐私与回答质量。

### 各阶段数据流向汇总

| 阶段 | 在哪里运行 | 涉及原始聊天量 | 是否外发 |
|------|-----------|--------------|---------|
| FTS5 关键词索引构建 | 本地 SQLite | 全量 | ❌ |
| 语义向量索引构建 | 本地 Ollama Embedding | 全量 | ❌ |
| 记忆提炼（未配置专用模型） | **主 LLM（可能云端）** | **全量** | ⚠️ 外发 |
| 记忆提炼（配置本地模型） | 本地 Ollama | 全量 | ❌ |
| 混合检索 · 查询改写 | **主 LLM（可能云端）** | 仅用户问句 | ⚠️ 外发（极少） |
| 混合检索 · 生成回答 | **主 LLM（可能云端）** | 相关片段（约几十条） | ⚠️ 外发（少量） |
| 全量分析 · 生成回答 | **主 LLM（可能云端）** | 时间范围内全量 | ⚠️ 外发（大量） |

> **结论**：若对隐私有顾虑，最关键的两个设置是：
> 1. 「记忆提炼模型」配置为本地 Ollama，防止全量聊天外发。
> 2. 日常 Q&A 优先使用「混合检索」而非「全量分析」，LLM 只看到片段。
## 分析历史持久化

### 存储机制

AI 对话历史存储在 SQLite 数据库 `ai_analysis.db` 中，与 FTS5 索引共用同一文件。

**默认路径**

| 运行模式 | 路径 |
|---------|------|
| macOS App | `~/Library/Application Support/WeLink/ai_analysis.db` |
| Docker / CLI | 与 `preferences.json` 同目录 |
| 自定义 | `preferences.json` 中 `ai_analysis_db_path` 字段指定 |

**表结构 `ai_conversations`**

```sql
CREATE TABLE IF NOT EXISTS ai_conversations (
    key        TEXT    NOT NULL PRIMARY KEY,  -- contact:{username} 或 group:{username}
    messages   TEXT    NOT NULL DEFAULT '[]', -- JSON 数组，元素为 {role, content}
    updated_at INTEGER NOT NULL               -- Unix 秒时间戳
);
```

### 前端持久化策略

- **加载**：组件挂载时调用 `GET /api/ai/conversations?key=`，每个 key 仅加载一次（由 `dbLoaded` 标记控制），避免重复请求。
- **保存**：每次消息更新后，防抖 800ms 触发 `PUT /api/ai/conversations`，仅保存 `streaming=false` 的已完成消息。
- **清除**：用户手动清空时调用 `DELETE /api/ai/conversations?key=`。

### 历史记录接口

**`GET /api/ai/conversations?key=contact:wxid_abc123`** — 加载历史

```json
{
  "messages": [
    { "role": "user",      "content": "请分析我们的聊天关系" },
    { "role": "assistant", "content": "根据聊天记录分析..." }
  ]
}
```

> 若无历史记录，`messages` 为空数组，不返回错误。

**`PUT /api/ai/conversations`** — 保存历史

```json
{
  "key": "contact:wxid_abc123",
  "messages": [
    { "role": "user",      "content": "请分析我们的聊天关系" },
    { "role": "assistant", "content": "根据聊天记录分析..." }
  ]
}
```

```json
{ "ok": true }
```

**`DELETE /api/ai/conversations?key=contact:wxid_abc123`** — 删除历史

```json
{ "ok": true }
```
## API 端点汇总

| 方法 | 路径 | 说明 | 响应类型 |
|------|------|------|---------|
| `PUT` | `/api/preferences/llm` | 保存 LLM + Embedding 配置 | JSON |
| `GET` | `/api/auth/gemini/url` | 获取 Google OAuth 授权链接 | JSON |
| `GET` | `/api/auth/gemini/callback` | Google OAuth 回调（浏览器跳转） | HTML |
| `GET` | `/api/auth/gemini/status` | 查询 Gemini 授权状态 | JSON |
| `DELETE` | `/api/auth/gemini` | 撤销 Gemini OAuth 授权 | JSON |
| `POST` | `/api/ai/analyze` | 全量分析（SSE 流式） | SSE |
| `POST` | `/api/ai/complete` | 非流式单次补全（分段摘要） | JSON |
| `POST` | `/api/ai/rag/build-index` | 构建/重建 FTS5 关键词索引（SSE 进度） | SSE |
| `GET` | `/api/ai/rag/index-status` | 查询 FTS5 索引状态 | JSON |
| `POST` | `/api/ai/vec/build-index` | 启动语义向量索引后台构建 | JSON |
| `GET` | `/api/ai/vec/build-progress` | 轮询向量索引构建进度 | JSON |
| `GET` | `/api/ai/vec/index-status` | 查询向量索引状态 | JSON |
| `POST` | `/api/ai/llm/test` | 测试主 LLM 连接 | JSON |
| `POST` | `/api/ai/vec/test-embedding` | 测试 Embedding 连接 | JSON |
| `POST` | `/api/ai/mem/test` | 测试记忆提炼模型连接 | JSON |
| `GET` | `/api/ai/mem/status` | 查询已提炼记忆事实数量 | JSON |
| `GET` | `/api/ai/mem/facts` | 获取全部记忆事实列表 | JSON |
| `POST` | `/api/ai/mem/build` | 独立触发记忆事实提炼（不重建向量索引） | JSON |
| `POST` | `/api/ai/rag` | 混合检索并流式回答（SSE） | SSE |
| `GET` | `/api/ai/conversations` | 加载对话历史 | JSON |
| `PUT` | `/api/ai/conversations` | 保存对话历史 | JSON |
| `DELETE` | `/api/ai/conversations` | 删除对话历史 | JSON |

### 通用错误响应

```json
{ "error": "请先在设置中配置 AI 接口" }
```

| HTTP 状态码 | 含义 |
|------------|------|
| `400` | 请求参数缺失或格式错误 |
| `500` | 后端处理失败（数据库错误、LLM 调用失败等） |

SSE 流中的错误通过独立事件推送，不中断连接：

```
data: {"error":"API 错误 401：Unauthorized"}

data: {"done":true}
```
