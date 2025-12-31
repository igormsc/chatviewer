let currentConversationId = null;
let conversations = [];

function escapeHtml(text) {
    const div = document.createElement('div');
    div.textContent = text;
    return div.innerHTML;
}

function formatContent(content) {
    if (!content) return '';

    const html = marked.parse(content, {
        breaks: true,  
        gfm: true,     
        headerIds: true,
        highlight: function (code, lang) {
            return `<pre><code class="language-${lang}">${escapeHtml(code)}</code></pre>`;
        }
    });

    return html;
}

function getFragmentColor(fragmentType) {
    switch (fragmentType) {
        case 'REQUEST':
            return '#10B981';
        case 'RESPONSE':
            return '#3B82F6';
        case 'THINK':
            return '#8B5CF6';
        default:
            return '#6B7280';
    }
}

function getFragmentEmoji(fragmentType) {
    switch (fragmentType) {
        case 'REQUEST':
            return '👤';
        case 'RESPONSE':
            return '🤖';
        case 'THINK':
            return '💭';
        default:
            return '•';
    }
}

function getFragmentDisplayName(fragmentType) {
    switch (fragmentType) {
        case 'REQUEST':
            return 'You';
        case 'RESPONSE':
            return 'Response';
        case 'THINK':
            return 'Thinking';
        default:
            return fragmentType;
    }
}

function renderConversationList() {
    const container = document.getElementById('conversation-list');

    if (conversations.length === 0) {
        container.innerHTML = '<div class="empty-state"><p>No conversations found</p></div>';
        return;
    }

    let html = '';
    let currentLetter = '';

    conversations.forEach(conv => {
        if (conv.first_letter !== currentLetter) {
            currentLetter = conv.first_letter;
            html += `<div style="color: #6b7280; font-weight: 600; padding: 8px 16px; margin-top: 8px;">${currentLetter}</div>`;
        }

        html += `
                <div class="conversation-item" onclick="loadConversation('${conv.id}')" id="conv-${conv.id}">
                    <div class="conversation-title">
                        ${escapeHtml(conv.title)}
                        ${conv.has_thinking ? '<span class="thinking-badge">💭</span>' : ''}
                    </div>
                    <div class="conversation-meta">
                        <span class="messages">${conv.message_count} messages</span>
                        <span class="date">${conv.updated_at}</span>
                    </div>
                </div>
            `;
    });

    container.innerHTML = html;
}

async function loadConversation(id) {
    try {
        console.log('Loading conversation:', id);

        document.querySelectorAll('.conversation-item').forEach(item => {
            item.classList.remove('active');
        });

        const selectedItem = document.getElementById(`conv-${id}`);
        if (selectedItem) {
            selectedItem.classList.add('active');
        }

        const emptyStateHeader = document.getElementById('empty-state-header');
        const conversationHeader = document.getElementById('conversation-header');
        const messagesContainer = document.getElementById('messages-container');

        if (emptyStateHeader) emptyStateHeader.style.display = 'none';
        if (conversationHeader) conversationHeader.style.display = 'block';

        messagesContainer.innerHTML = `
                <div class="loading">
                    <div class="spinner"></div>
                    <p>Loading conversation...</p>
                </div>
            `;

        const response = await fetch(`/api/conversation/${id}`);
        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }

        const conversation = await response.json();
        console.log('Conversation loaded:', conversation.title);

        currentConversationId = id;

        renderConversation(conversation);
    } catch (error) {
        console.error('Failed to load conversation:', error);

        const messagesContainer = document.getElementById('messages-container');
        messagesContainer.innerHTML = '<div class="empty-state"><p>Failed to load conversation: ' + error.message + '</p></div>';

        const emptyStateHeader = document.getElementById('empty-state-header');
        const conversationHeader = document.getElementById('conversation-header');
        if (emptyStateHeader) emptyStateHeader.style.display = 'block';
        if (conversationHeader) conversationHeader.style.display = 'none';
    }
}

function renderConversation(conv) {
    const header = document.getElementById('conversation-header');
    if (!header) return;

    header.innerHTML = `
            <h2>${escapeHtml(conv.title)}</h2>
            <div class="conversation-info">
                <span>📅 Created: ${conv.inserted_at}</span>
                <span>🔄 Updated: ${conv.updated_at}</span>
                <span>💬 Messages: ${conv.messages.length}</span>
                <span>📊 Words: ${conv.stats.total_words}</span>
            </div>
        `;

    document.getElementById('empty-state-header').style.display = 'none';
    header.style.display = 'block';

    const container = document.getElementById('messages-container');
    if (!container) return;

    let html = '';

    conv.messages.forEach(msg => {
        const isThinking = msg.model === 'deepseek-reasoner';

        html += `<div class="message ${msg.role}">`;

        if (msg.fragments && msg.fragments.length > 0) {
            msg.fragments.forEach((frag, index) => {
                const fragmentColor = getFragmentColor(frag.type);
                const fragmentEmoji = getFragmentEmoji(frag.type);
                const fragmentName = getFragmentDisplayName(frag.type);

                html += `
                        <div class="fragment-container" style="border-left-color: ${fragmentColor}">
                            <div class="fragment-header">
                                <div class="fragment-emoji">${fragmentEmoji}</div>
                                <div class="fragment-sender">${fragmentName}</div>
                                <div class="fragment-meta">
                                    ${frag.type !== 'RESPONSE' && msg.model && msg.model !== 'deepseek-chat' ?
                        `<span class="model-badge">${escapeHtml(msg.model)}</span>` : ''}
                                    ${index === 0 ? `<span>${escapeHtml(msg.timestamp)}</span>` : ''}
                                </div>
                            </div>
                            <div class="fragment-content">${formatContent(frag.content)}</div>
                        </div>
                    `;
            });
        }

        html += `</div>`;
    });

    container.innerHTML = html;
    container.scrollTop = 0;
}

async function loadConversations() {
    try {
        const response = await fetch('/api/conversations');
        conversations = await response.json();
        renderConversationList();
    } catch (error) {
        console.error('Failed to load conversations:', error);
        document.getElementById('conversation-list').innerHTML =
            '<div class="empty-state"><p>Failed to load conversations</p></div>';
    }
}

document.addEventListener('DOMContentLoaded', function () {
    loadConversations();
});

document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && currentConversationId) {
        document.querySelectorAll('.conversation-item').forEach(item => {
            item.classList.remove('active');
        });

        const emptyStateHeader = document.getElementById('empty-state-header');
        const conversationHeader = document.getElementById('conversation-header');
        const messagesContainer = document.getElementById('messages-container');

        if (emptyStateHeader) emptyStateHeader.style.display = 'block';
        if (conversationHeader) conversationHeader.style.display = 'none';
        if (messagesContainer) messagesContainer.innerHTML = '';

        currentConversationId = null;
    }

    if ((e.ctrlKey || e.metaKey) && e.key === 'f') {
        e.preventDefault();
    }
});