class SessionClient {
	constructor(sessionID) {
		this.sessionID = sessionID;
		this.ws = null;
		this.username = null;
		this.handlers = {};
		this.reconnectAttempts = 0;
		this.reconnectDelay = 3000;
	}

	connect(username) {
		this.username = username || `User${Math.floor(Math.random() * 1000)}`;
		const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
		const wsUrl = `${protocol}//${window.location.host}/ws/${this.sessionID}?username=${encodeURIComponent(this.username)}`;
		
		this.ws = new WebSocket(wsUrl);

		this.ws.onopen = () => {
			console.log(`Connected to session as ${this.username}`);
			this.handleEvent('connect', {});
		};

		this.ws.onmessage = (event) => {
			try {
				const message = JSON.parse(event.data);
				this.handleMessage(message);
			} catch (error) {
				console.error('Failed to parse WebSocket message:', error);
			}
		};

		this.ws.onclose = () => {
			console.log('Disconnected from session');
			this.handleEvent('disconnect', {});
			
			if (this.reconnectAttempts < 5) {
				this.reconnectAttempts++;
				setTimeout(() => this.connect(this.username), this.reconnectDelay);
				this.reconnectDelay *= 1.5;
			}
		};

		this.ws.onerror = (error) => {
			console.error('WebSocket error:', error);
		};
	}

	handleMessage(message) {
		const handler = this.handlers[message.type];
		if (handler) {
			handler(message.data);
		}

		switch (message.type) {
			case 'init':
				document.getElementById('code-editor').value = message.data.code;
				document.getElementById('language-select').value = message.data.language;
				break;
				
			case 'user_count':
				this.updateUserCount(message.data);
				break;
				
			case 'join':
				this.addChatMessage('System', `${message.username} joined the session`);
				break;
				
			case 'leave':
				this.addChatMessage('System', `${message.username} left the session`);
				break;
				
			case 'chat':
				this.addChatMessage(message.username, message.data);
				break;
				
			case 'code':
				this.broadcastCodeChange(message.data);
				break;
				
			case 'execution':
				this.showExecutionResult(message.username, message.data);
				break;
		}
	}

	broadcastCodeChange(code) {
		document.getElementById('code-editor').value = code;
		this.send({
			type: 'code',
			session_id: this.sessionID,
			data: code,
		});
	}

	addChatMessage(username, message) {
		const messagesDiv = document.getElementById('chat-messages');
		const msgDiv = document.createElement('div');
		msgDiv.className = 'chat-message';
		msgDiv.innerHTML = `
			<span class="chat-username">${username}:</span>
			<span class="chat-text">${this.escapeHtml(message)}</span>
		`;
		messagesDiv.appendChild(msgDiv);
		messagesDiv.scrollTop = messagesDiv.scrollHeight;
	}

	sendChat(message) {
		this.send({
			type: 'chat',
			session_id: this.sessionID,
			username: this.username,
			data: message,
		});
	}

	showExecutionResult(username, result) {
		const consoleManager = window.consoleManager;
		if (result.success) {
			if (result.output) {
				consoleManager.append(result.output, 'output');
			}
		} else {
			if (result.error) {
				consoleManager.append(result.error, 'error');
			}
		}
		
		this.addChatMessage('System', `${username} executed code`);
	}

	updateUserCount(count) {
		const usersElement = document.getElementById('connected-users');
		if (usersElement) {
			usersElement.textContent = `Users: ${count}`;
		}
	}

	on(type, handler) {
		this.handlers[type] = handler;
	}

	send(message) {
		if (this.ws && this.ws.readyState === WebSocket.OPEN) {
			this.ws.send(JSON.stringify(message));
		}
	}

	escapeHtml(text) {
		const div = document.createElement('div');
		div.textContent = text;
		return div.innerHTML;
	}

	handleEvent(type, data) {
		switch (type) {
			case 'connect':
				this.updateAvatars(1);
				break;
			case 'disconnect':
				this.updateAvatars(-1);
				break;
		}
	}

	updateAvatars(count) {
		const avatarsElement = document.getElementById('user-avatars');
		if (avatarsElement) {
			const avatarColors = ['bg-blue-500', 'bg-green-500', 'bg-purple-500', 'bg-red-500', 'bg-yellow-500'];
			let html = '';
			for (let i = 0; i < count; i++) {
				const color = avatarColors[i % avatarColors.length];
				html += `<span class="w-8 h-8 ${color} rounded-full"></span>`;
			}
			avatarsElement.innerHTML = html;
		}
	}
}

window.addEventListener('DOMContentLoaded', () => {
	const sessionID = window.location.pathname.split('/session/')[1];
	if (sessionID) {
		const savedUsername = localStorage.getItem('fragment_username');
		if (savedUsername) {
			const usernameInput = document.getElementById('username');
			if (usernameInput) {
				usernameInput.value = savedUsername;
			}
		}

		window.sessionClient = new SessionClient(sessionID);
		window.sessionClient.connect(savedUsername);
	}
});
