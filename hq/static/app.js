const apiBase = '';
let selectedServer = null;

const formatBytes = (bytes) => {
  if (bytes === 0) return '0 B';
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(1024));
  return `${(bytes / Math.pow(1024, i)).toFixed(1)} ${sizes[i]}`;
};

const formatPercent = (value) => `${value.toFixed(2)}%`;

const formatDateTime = (value) => {
  const date = new Date(value);
  return date.toLocaleString();
};

const buildStatusChip = (status) => {
  const state = status === 'Online' || status === 'Running' ? 'online' : 'offline';
  return `<span class="status-chip ${state}">${status}</span>`;
};

const setServerDetails = (serverId) => {
  selectedServer = serverId;
  document.getElementById('detailHeader').textContent = serverId;
  document.getElementById('detailSubtitle').textContent = 'Fetching metrics and service state...';

  Promise.all([
    fetch(`${apiBase}/servers/${serverId}/stats`).then((res) => res.json()),
    fetch(`${apiBase}/servers/${serverId}/services`).then((res) => res.json()),
  ])
    .then(([stats, services]) => {
      document.getElementById('cpuValue').textContent = formatPercent(stats.cpu_usage_percent);
      document.getElementById('memoryValue').textContent = formatBytes(stats.memory_used);
      document.getElementById('diskValue').textContent = formatBytes(stats.disk_used);
      document.getElementById('reportValue').textContent = formatDateTime(stats.timestamp);

      const serviceBody = document.getElementById('serviceTableBody');
      serviceBody.innerHTML = services
        .map(
          (service) => `
            <tr>
              <td>${service.service_name}</td>
              <td>${buildStatusChip(service.is_running ? 'Running' : 'Stopped')}</td>
              <td>${formatPercent(service.cpu_usage_percent)}</td>
              <td>${formatBytes(service.memory_used)}</td>
            </tr>
          `,
        )
        .join('');

      document.getElementById('detailSubtitle').textContent = 'Live server health and service state overview';
    })
    .catch(() => {
      document.getElementById('detailSubtitle').textContent = 'Unable to fetch detailed metrics. Try refreshing.';
    });
};

const refreshDashboard = () => {
  document.getElementById('detailSubtitle').textContent = 'Refreshing dashboard...';
  fetch(`${apiBase}/servers`)
    .then((res) => res.json())
    .then((servers) => {
      const totalServers = servers.length;
      const onlineServers = servers.filter((s) => s.status === 'Online').length;
      const serverBody = document.getElementById('serverTableBody');

      serverBody.innerHTML = servers
        .map(
          (server) => `
            <tr data-server-id="${server.server_id}">
              <td>${server.server_id}</td>
              <td>${buildStatusChip(server.status)}</td>
              <td>${formatDateTime(server.last_seen)}</td>
            </tr>
          `,
        )
        .join('');

      document.getElementById('totalServers').textContent = totalServers;
      document.getElementById('onlineServers').textContent = onlineServers;
      document.getElementById('lastUpdate').textContent = formatDateTime(new Date());

      serverBody.querySelectorAll('tr').forEach((row) => {
        row.addEventListener('click', () => setServerDetails(row.dataset.serverId));
      });

      if (servers.length > 0) {
        const serverToSelect = selectedServer || servers[0].server_id;
        setServerDetails(serverToSelect);
      }
    })
    .catch(() => {
      document.getElementById('detailSubtitle').textContent = 'Unable to fetch servers. Check if HQ is running.';
    });
};

window.addEventListener('load', () => {
  document.getElementById('refreshButton').addEventListener('click', refreshDashboard);
  refreshDashboard();
  setInterval(refreshDashboard, 10000);
});
