'use strict';
'require view';
'require fs';
'require ui';
'require poll';

return view.extend({
	load: function() {
		return fs.exec('/usr/libexec/tunnelmx-status').then(function(res) {
			if (res && res.code === 0 && res.stdout) {
				try {
					return JSON.parse(res.stdout);
				} catch (e) {}
			}
			return { running: false, version: '', server: '', device: '' };
		}).catch(function() {
			return { running: false, version: '', server: '', device: '' };
		});
	},

	handleService: function(action) {
		return fs.exec('/etc/init.d/lanrelay', [action]).then(function(res) {
			if (res && res.code !== 0) {
				ui.addNotification(null, E('p', _('操作失败：') + (res.stderr || ('exit ' + res.code))), 'danger');
			}
			return this.load();
		}.bind(this)).then(function(data) {
			this.updateView(data);
		}.bind(this)).catch(function(err) {
			ui.addNotification(null, E('p', _('执行失败：') + (err.message || err)), 'danger');
		});
	},

	updateView: function(data) {
		var statusEl = document.getElementById('tunnelmx-running');
		var verEl = document.getElementById('tunnelmx-version');
		var devEl = document.getElementById('tunnelmx-device');
		var srvEl = document.getElementById('tunnelmx-server');

		if (statusEl) {
			statusEl.textContent = data.running ? _('运行中') : _('未运行');
			statusEl.style.color = data.running ? '#059669' : '#dc2626';
			statusEl.style.fontWeight = '600';
		}
		if (verEl) verEl.textContent = data.version || '-';
		if (devEl) devEl.textContent = data.device || _('尚未登记（启动后自动生成）');
		if (srvEl) {
			srvEl.textContent = '';
			if (data.server && data.server.indexOf('https://') === 0) {
				srvEl.appendChild(E('a', {
					href: data.server,
					target: '_blank',
					rel: 'noopener noreferrer'
				}, data.server));
			} else {
				srvEl.textContent = data.server || '-';
			}
		}
	},

	render: function(data) {
		var self = this;

		poll.add(function() {
			return self.load().then(function(next) {
				self.updateView(next);
			});
		}, 5);

		var makeRow = function(label, id) {
			return E('tr', { 'class': 'tr' }, [
				E('td', { 'class': 'td left', 'style': 'width: 30%; font-weight: 600;' }, label),
				E('td', { 'class': 'td left', 'id': id }, '-')
			]);
		};

		var root = E('div', { 'class': 'cbi-map' }, [
			E('h2', {}, 'TunnelMX'),
			E('div', { 'class': 'cbi-map-descr' }, _('内网穿透客户端状态与服务控制。请在控制面板审核此设备并配置域名映射。')),
			E('div', { 'class': 'cbi-section' }, [
				E('table', { 'class': 'table' }, [
					makeRow(_('运行状态'), 'tunnelmx-running'),
					makeRow(_('客户端版本'), 'tunnelmx-version'),
					makeRow(_('设备 ID'), 'tunnelmx-device'),
					makeRow(_('控制面板地址'), 'tunnelmx-server')
				]),
				E('div', { 'class': 'cbi-page-actions', 'style': 'margin-top: 16px; display: flex; gap: 8px;' }, [
					E('button', {
						'class': 'btn cbi-button cbi-button-apply',
						'click': ui.createHandlerFn(this, 'handleService', 'start')
					}, _('启动')),
					E('button', {
						'class': 'btn cbi-button cbi-button-action',
						'click': ui.createHandlerFn(this, 'handleService', 'restart')
					}, _('重启')),
					E('button', {
						'class': 'btn cbi-button cbi-button-reset',
						'click': ui.createHandlerFn(this, 'handleService', 'stop')
					}, _('停止'))
				])
			])
		]);

		setTimeout(function() {
			self.updateView(data);
		}, 0);

		return root;
	},

	handleSaveApply: null,
	handleSave: null,
	handleReset: null
});
