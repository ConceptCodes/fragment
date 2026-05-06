window.addEventListener('DOMContentLoaded', () => {
	const sessionID = window.location.pathname.split('/session/')[1];
	const client = window.sessionClient;

	if (sessionID && client) {
		client.on('code', (data) => {
			client.send({
				type: 'code',
				session_id: sessionID,
				data: data.code,
			});
		});

		client.on('chat', (data) => {
			const username = document.getElementById('username').value || 'Anonymous';
			client.send({
				type: 'chat',
				session_id: sessionID,
				username: username,
				data: data.message,
			});
		});

		client.on('execution', (result) => {
			client.send({
				type: 'execution',
				session_id: sessionID,
				data: result,
			});
		});

		client.send({
			type: 'init',
			session_id: sessionID,
			data: document.getElementById('code-editor').value,
			language: document.getElementById('language-select').value,
		});

		document.getElementById('toggle-chat').addEventListener('click', () => {
			const sidebar = document.getElementById('chat-sidebar');
			sidebar.classList.toggle('collapsed');
			const button = document.getElementById('toggle-chat');
			button.textContent = sidebar.classList.contains('collapsed') ? '+' : '-';
		});

		document.getElementById('clear-console').addEventListener('click', () => {
			window.consoleManager.clear();
		});

		document.getElementById('execute-btn').addEventListener('click', async () => {
			const code = document.getElementById('code-editor').value;
			const language = document.getElementById('language-select').value;
			
			if (!code.trim()) {
				return;
			}

			const result = await window.codeRuntime.execute(code, language);
			
			client.send({
				type: 'execution',
				session_id: sessionID,
				data: result,
			});
		});

		document.getElementById('share-btn').addEventListener('click', () => {
			const url = window.location.href;
			navigator.clipboard.writeText(url).then(() => {
				alert('Link copied to clipboard!');
			}).catch(() => {
				alert('Failed to copy link');
			});
		});

		document.getElementById('download-btn').addEventListener('click', () => {
			const code = document.getElementById('code-editor').value;
			const language = document.getElementById('language-select').value;
			
			const extensions = {
				'go': 'go',
				'typescript': 'ts',
				'javascript': 'js',
				'python': 'py',
			};
			
			const extension = extensions[language] || 'txt';
			const filename = `code.${extension}`;
			
			const blob = new Blob([code], { type: 'text/plain' });
			const url = URL.createObjectURL(blob);
			const a = document.createElement('a');
			a.href = url;
			a.download = filename;
			document.body.appendChild(a);
			a.click();
			document.body.removeChild(a);
			URL.revokeObjectURL(url);
		});

		document.getElementById('send-chat').addEventListener('click', () => {
			const usernameInput = document.getElementById('username');
			const messageInput = document.getElementById('chat-message');
			
			if (usernameInput.value.trim() && messageInput.value.trim()) {
				client.sendChat(messageInput.value);
				messageInput.value = '';
			}
		});

		document.getElementById('language-select').addEventListener('change', () => {
			client.send({
				type: 'code',
				session_id: sessionID,
				data: document.getElementById('code-editor').value,
			});
		});

		const usernameInput = document.getElementById('username');
		usernameInput.addEventListener('input', () => {
			const username = usernameInput.value.trim();
			if (username) {
				localStorage.setItem('fragment_username', username);
			}
		});
	}
});
