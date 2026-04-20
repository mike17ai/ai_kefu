package handler

const indexHTML = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>AI 智能客服</title>
    <style>
        * { margin: 0; padding: 0; box-sizing: border-box; }
        body {
            font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            height: 100vh;
            display: flex;
            justify-content: center;
            align-items: center;
        }
        .chat-container {
            width: 100%;
            max-width: 900px;
            height: 92vh;
            background: #fff;
            border-radius: 20px;
            box-shadow: 0 20px 60px rgba(0,0,0,0.3);
            display: flex;
            flex-direction: column;
            overflow: hidden;
        }
        .chat-header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 16px 24px;
            display: flex;
            align-items: center;
            justify-content: space-between;
        }
        .chat-header h1 {
            font-size: 18px;
            font-weight: 600;
            display: flex;
            align-items: center;
            gap: 10px;
        }
        .chat-header .status {
            width: 10px;
            height: 10px;
            background: #4ade80;
            border-radius: 50%;
            display: inline-block;
            box-shadow: 0 0 8px rgba(74, 222, 128, 0.6);
        }
        .header-actions {
            display: flex;
            gap: 8px;
            align-items: center;
        }
        .btn-header {
            background: rgba(255,255,255,0.2);
            border: none;
            color: white;
            padding: 6px 14px;
            border-radius: 8px;
            cursor: pointer;
            font-size: 13px;
            transition: background 0.2s;
        }
        .btn-header:hover { background: rgba(255,255,255,0.35); }
        .rag-badge {
            font-size: 11px;
            padding: 3px 8px;
            border-radius: 10px;
            background: rgba(255,255,255,0.25);
        }
        .rag-badge.off { background: rgba(255,100,100,0.3); }
        .main-area {
            flex: 1;
            display: flex;
            overflow: hidden;
        }
        .sidebar {
            width: 220px;
            background: #f1f5f9;
            border-right: 1px solid #e2e8f0;
            display: flex;
            flex-direction: column;
            overflow: hidden;
        }
        .sidebar-header {
            padding: 12px 16px;
            font-size: 13px;
            font-weight: 600;
            color: #64748b;
            border-bottom: 1px solid #e2e8f0;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .sidebar-header button {
            background: none;
            border: none;
            font-size: 18px;
            cursor: pointer;
            color: #667eea;
            line-height: 1;
        }
        .session-list {
            flex: 1;
            overflow-y: auto;
        }
        .session-item {
            padding: 10px 16px;
            cursor: pointer;
            border-bottom: 1px solid #e2e8f0;
            transition: background 0.15s;
            position: relative;
        }
        .session-item:hover { background: #e2e8f0; }
        .session-item.active { background: #ddd6fe; }
        .session-item .session-title {
            font-size: 13px;
            color: #1e293b;
            white-space: nowrap;
            overflow: hidden;
            text-overflow: ellipsis;
        }
        .session-item .session-time {
            font-size: 11px;
            color: #94a3b8;
            margin-top: 2px;
        }
        .session-item .btn-delete {
            position: absolute;
            right: 8px;
            top: 50%;
            transform: translateY(-50%);
            background: none;
            border: none;
            color: #94a3b8;
            cursor: pointer;
            font-size: 14px;
            display: none;
        }
        .session-item:hover .btn-delete { display: block; }
        .session-item .btn-delete:hover { color: #ef4444; }
        .chat-area {
            flex: 1;
            display: flex;
            flex-direction: column;
            min-width: 0;
        }
        .chat-messages {
            flex: 1;
            overflow-y: auto;
            padding: 24px;
            display: flex;
            flex-direction: column;
            gap: 16px;
            background: #f8fafc;
        }
        .message {
            display: flex;
            gap: 12px;
            max-width: 80%;
            animation: fadeIn 0.3s ease;
        }
        @keyframes fadeIn {
            from { opacity: 0; transform: translateY(10px); }
            to { opacity: 1; transform: translateY(0); }
        }
        .message.user {
            align-self: flex-end;
            flex-direction: row-reverse;
        }
        .message .avatar {
            width: 40px;
            height: 40px;
            border-radius: 50%;
            display: flex;
            align-items: center;
            justify-content: center;
            font-size: 18px;
            flex-shrink: 0;
        }
        .message.bot .avatar { background: linear-gradient(135deg, #667eea, #764ba2); }
        .message.user .avatar { background: linear-gradient(135deg, #f093fb, #f5576c); }
        .message .bubble {
            padding: 12px 18px;
            border-radius: 18px;
            line-height: 1.6;
            font-size: 15px;
            white-space: pre-wrap;
            word-break: break-word;
        }
        .message.bot .bubble {
            background: white;
            color: #1e293b;
            border-bottom-left-radius: 4px;
            box-shadow: 0 2px 8px rgba(0,0,0,0.06);
        }
        .message.user .bubble {
            background: linear-gradient(135deg, #667eea, #764ba2);
            color: white;
            border-bottom-right-radius: 4px;
        }
        .source-tag {
            display: inline-block;
            font-size: 11px;
            color: #667eea;
            background: #f0f0ff;
            padding: 2px 8px;
            border-radius: 8px;
            margin-top: 6px;
        }
        .typing-indicator { display: flex; gap: 4px; padding: 4px 0; }
        .typing-indicator span {
            width: 8px; height: 8px;
            background: #94a3b8;
            border-radius: 50%;
            animation: bounce 1.4s infinite ease-in-out;
        }
        .typing-indicator span:nth-child(1) { animation-delay: 0s; }
        .typing-indicator span:nth-child(2) { animation-delay: 0.2s; }
        .typing-indicator span:nth-child(3) { animation-delay: 0.4s; }
        @keyframes bounce {
            0%, 80%, 100% { transform: scale(0); }
            40% { transform: scale(1); }
        }
        .chat-input {
            padding: 16px 24px;
            background: white;
            border-top: 1px solid #e2e8f0;
            display: flex;
            gap: 12px;
            align-items: flex-end;
        }
        .chat-input textarea {
            flex: 1;
            border: 2px solid #e2e8f0;
            border-radius: 12px;
            padding: 12px 16px;
            font-size: 15px;
            resize: none;
            outline: none;
            font-family: inherit;
            max-height: 120px;
            transition: border-color 0.2s;
        }
        .chat-input textarea:focus { border-color: #667eea; }
        .chat-input button {
            background: linear-gradient(135deg, #667eea, #764ba2);
            color: white;
            border: none;
            padding: 12px 24px;
            border-radius: 12px;
            font-size: 15px;
            cursor: pointer;
            transition: transform 0.2s, opacity 0.2s;
            white-space: nowrap;
        }
        .chat-input button:hover { transform: scale(1.05); }
        .chat-input button:disabled { opacity: 0.6; cursor: not-allowed; transform: none; }
        .welcome {
            text-align: center;
            padding: 40px 20px;
            color: #64748b;
        }
        .welcome .icon { font-size: 48px; margin-bottom: 16px; }
        .welcome h2 { color: #1e293b; margin-bottom: 8px; }
        .welcome p { font-size: 14px; line-height: 1.8; }
        .quick-actions {
            display: flex;
            flex-wrap: wrap;
            gap: 8px;
            justify-content: center;
            margin-top: 20px;
        }
        .quick-actions button {
            background: white;
            border: 1px solid #e2e8f0;
            padding: 8px 16px;
            border-radius: 20px;
            font-size: 13px;
            cursor: pointer;
            color: #475569;
            transition: all 0.2s;
        }
        .quick-actions button:hover {
            border-color: #667eea;
            color: #667eea;
            background: #f0f0ff;
        }
    </style>
</head>
<body>
    <div class="chat-container">
        <div class="chat-header">
            <h1><span class="status"></span> AI 智能客服</h1>
            <div class="header-actions">
                <span class="rag-badge" id="ragBadge">知识库: 加载中</span>
                <button class="btn-header" onclick="rebuildKB()">重建知识库</button>
                <button class="btn-header" onclick="clearChat()">清除对话</button>
            </div>
        </div>
        <div class="main-area">
            <div class="sidebar">
                <div class="sidebar-header">
                    <span>会话列表</span>
                    <button onclick="newSession()" title="新建会话">+</button>
                </div>
                <div class="session-list" id="sessionList"></div>
            </div>
            <div class="chat-area">
                <div class="chat-messages" id="messages">
                    <div class="welcome">
                        <div class="icon">🤖</div>
                        <h2>你好，我是 AI 智能客服</h2>
                        <p>有任何问题都可以问我，我会基于知识库为你提供准确答案！</p>
                        <div class="quick-actions">
                            <button onclick="sendQuick('退换货政策是什么？')">退换货政策</button>
                            <button onclick="sendQuick('如何联系人工客服？')">联系人工客服</button>
                            <button onclick="sendQuick('营业时间是什么？')">营业时间</button>
                            <button onclick="sendQuick('如何升级到高级版？')">升级高级版</button>
                            <button onclick="sendQuick('产品如何激活？')">产品激活</button>
                        </div>
                    </div>
                </div>
                <div class="chat-input">
                    <textarea id="input" rows="1" placeholder="输入您的问题..." onkeydown="handleKey(event)"></textarea>
                    <button id="sendBtn" onclick="sendMessage()">发送</button>
                </div>
            </div>
        </div>
    </div>

    <script>
        let ws = null;
        let sessionId = 'sess_' + Date.now();
        let isStreaming = false;
        const messagesEl = document.getElementById('messages');
        const inputEl = document.getElementById('input');
        const sendBtn = document.getElementById('sendBtn');

        // --- 知识库状态 ---
        function checkKBStatus() {
            fetch('/api/knowledge/status')
                .then(r => r.json())
                .then(data => {
                    const badge = document.getElementById('ragBadge');
                    if (data.initialized) {
                        badge.textContent = '知识库: 已加载 (' + data.chunk_count + ' 块)';
                        badge.className = 'rag-badge';
                    } else {
                        badge.textContent = '知识库: 未加载';
                        badge.className = 'rag-badge off';
                    }
                })
                .catch(() => {
                    document.getElementById('ragBadge').textContent = '知识库: 未知';
                    document.getElementById('ragBadge').className = 'rag-badge off';
                });
        }

        function rebuildKB() {
            fetch('/api/knowledge/rebuild', { method: 'POST' })
                .then(r => r.json())
                .then(data => {
                    alert(data.message || '知识库已重建');
                    checkKBStatus();
                })
                .catch(() => alert('重建失败'));
        }

        // --- 会话管理 ---
        function loadSessions() {
            fetch('/api/sessions')
                .then(r => r.json())
                .then(data => {
                    const list = document.getElementById('sessionList');
                    list.innerHTML = '';
                    (data.sessions || []).forEach(s => {
                        const div = document.createElement('div');
                        div.className = 'session-item' + (s.id === sessionId ? ' active' : '');
                        div.innerHTML =
                            '<div class="session-title">' + (s.title || s.id) + '</div>' +
                            '<div class="session-time">' + new Date(s.updated_at).toLocaleString() + '</div>' +
                            '<button class="btn-delete" onclick="deleteSession(\'' + s.id + '\', event)">×</button>';
                        div.onclick = function(e) {
                            if (e.target.classList.contains('btn-delete')) return;
                            switchSession(s.id);
                        };
                        list.appendChild(div);
                    });
                });
        }

        function newSession() {
            sessionId = 'sess_' + Date.now();
            clearMessages();
            loadSessions();
        }

        function switchSession(id) {
            sessionId = id;
            clearMessages();
            // 加载该会话的历史
            fetch('/api/sessions/' + id)
                .then(r => r.json())
                .then(data => {
                    if (data.messages) {
                        data.messages.forEach(m => {
                            appendMessage(m.role === 'user' ? 'user' : 'bot', m.content);
                        });
                    }
                });
            loadSessions();
        }

        function deleteSession(id, e) {
            e.stopPropagation();
            fetch('/api/sessions/' + id, { method: 'DELETE' })
                .then(() => {
                    if (id === sessionId) newSession();
                    loadSessions();
                });
        }

        // --- WebSocket ---
        function connectWS() {
            const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
            ws = new WebSocket(proto + '//' + location.host + '/api/chat/stream');

            ws.onmessage = function(e) {
                const data = JSON.parse(e.data);
                if (data.type === 'session') {
                    sessionId = data.session_id;
                    loadSessions();
                } else if (data.type === 'chunk') {
                    appendChunk(data.chunk);
                } else if (data.type === 'done') {
                    finishStreaming();
                    loadSessions();
                } else if (data.type === 'error') {
                    finishStreaming();
                    appendMessage('bot', '❌ ' + data.error);
                }
            };

            ws.onclose = function() {
                setTimeout(connectWS, 2000);
            };
        }

        // --- 消息渲染 ---
        function clearMessages() {
            messagesEl.innerHTML =
                '<div class="welcome">' +
                '<div class="icon">🤖</div>' +
                '<h2>你好，我是 AI 智能客服</h2>' +
                '<p>有任何问题都可以问我，我会基于知识库为你提供准确答案！</p>' +
                '</div>';
        }

        function appendMessage(role, text) {
            const welcome = messagesEl.querySelector('.welcome');
            if (welcome) welcome.remove();

            const div = document.createElement('div');
            div.className = 'message ' + role;
            div.innerHTML =
                '<div class="avatar">' + (role === 'bot' ? '🤖' : '😊') + '</div>' +
                '<div class="bubble">' + escapeHtml(text) + '</div>';
            messagesEl.appendChild(div);
            messagesEl.scrollTop = messagesEl.scrollHeight;
            return div;
        }

        let currentBotBubble = null;
        let currentBotText = '';

        function appendChunk(chunk) {
            if (!currentBotBubble) {
                const welcome = messagesEl.querySelector('.welcome');
                if (welcome) welcome.remove();

                const div = document.createElement('div');
                div.className = 'message bot';
                div.innerHTML =
                    '<div class="avatar">🤖</div>' +
                    '<div class="bubble"><span class="typing-indicator"><span></span><span></span><span></span></span></div>';
                messagesEl.appendChild(div);
                currentBotBubble = div.querySelector('.bubble');
                currentBotText = '';
            }
            currentBotText += chunk;
            currentBotBubble.textContent = currentBotText;
            messagesEl.scrollTop = messagesEl.scrollHeight;
        }

        function finishStreaming() {
            isStreaming = false;
            sendBtn.disabled = false;
            currentBotBubble = null;
            currentBotText = '';
        }

        // --- 发送消息 ---
        function sendMessage() {
            const text = inputEl.value.trim();
            if (!text || isStreaming) return;

            appendMessage('user', text);
            inputEl.value = '';
            inputEl.style.height = 'auto';
            isStreaming = true;
            sendBtn.disabled = true;

            if (ws && ws.readyState === WebSocket.OPEN) {
                ws.send(JSON.stringify({ session_id: sessionId, message: text }));
            } else {
                fetch('/api/chat', {
                    method: 'POST',
                    headers: { 'Content-Type': 'application/json' },
                    body: JSON.stringify({ session_id: sessionId, message: text })
                })
                .then(r => r.json())
                .then(data => {
                    if (data.reply) appendMessage('bot', data.reply);
                    if (data.session_id) sessionId = data.session_id;
                    finishStreaming();
                    loadSessions();
                })
                .catch(() => {
                    appendMessage('bot', '❌ 连接失败，请稍后重试');
                    finishStreaming();
                });
            }
        }

        function sendQuick(text) {
            inputEl.value = text;
            sendMessage();
        }

        function clearChat() {
            fetch('/api/sessions/' + sessionId + '/clear', { method: 'POST' });
            clearMessages();
        }

        function handleKey(e) {
            if (e.key === 'Enter' && !e.shiftKey) {
                e.preventDefault();
                sendMessage();
            }
        }

        function escapeHtml(text) {
            const div = document.createElement('div');
            div.textContent = text;
            return div.innerHTML;
        }

        // Auto-resize textarea
        inputEl.addEventListener('input', function() {
            this.style.height = 'auto';
            this.style.height = Math.min(this.scrollHeight, 120) + 'px';
        });

        // 初始化
        checkKBStatus();
        loadSessions();
        connectWS();
    </script>
</body>
</html>`
