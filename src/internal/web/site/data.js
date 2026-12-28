// Páginas de /status e /hostings: buscam o JSON cru e desenham os dados.
(() => {
  const view = document.body.dataset.view;
  const apiPath = view === 'status' ? '/status' : '/hostings';
  const refreshSeconds = view === 'status' ? 10 : 30;

  const updated = document.getElementById('updated');
  const error = document.getElementById('error');
  const refresh = document.getElementById('refresh');
  const rawUrl = document.getElementById('raw-url');
  const curlCommand = document.getElementById('curl-command');

  if (rawUrl) rawUrl.textContent = location.origin + apiPath;
  if (curlCommand) curlCommand.textContent = `curl ${location.origin}${apiPath}`;

  const showError = (message) => {
    error.textContent = message;
    error.hidden = false;
  };

  const clearError = () => {
    error.hidden = true;
    error.textContent = '';
  };

  const formatNumber = (value, digits = 2) =>
    Number(value || 0).toLocaleString('pt-BR', { maximumFractionDigits: digits });

  const formatUptime = (total) => {
    let seconds = Math.max(0, Math.floor(Number(total) || 0));
    const days = Math.floor(seconds / 86400);
    seconds %= 86400;
    const hours = Math.floor(seconds / 3600);
    seconds %= 3600;
    const minutes = Math.floor(seconds / 60);
    seconds %= 60;
    const parts = [];
    if (days) parts.push(`${days} d`);
    if (hours) parts.push(`${hours} h`);
    if (minutes) parts.push(`${minutes} min`);
    if (!days && !hours && (seconds || !minutes)) parts.push(`${seconds} s`);
    return parts.join(' ') || '0 s';
  };

  const addStat = (label, value, detail) => {
    const template = document.getElementById('stat-template');
    const card = template.content.firstElementChild.cloneNode(true);
    card.querySelector('.stat-label').textContent = label;
    card.querySelector('.stat-value').textContent = value;
    const detailNode = card.querySelector('.stat-detail');
    detailNode.textContent = detail;
    if (!detail) detailNode.hidden = true;
    document.getElementById('stats').append(card);
  };

  const renderStatus = (data) => {
    document.getElementById('stats').replaceChildren();
    const rooms = data.rooms || {};
    const traffic = data.traffic || {};
    const cpu = data.cpu || {};
    const memory = data.memory || {};

    addStat('Tempo no ar', formatUptime(data.uptime_seconds), 'desde que o servidor subiu');
    addStat(
      'Salas abertas',
      formatNumber(rooms.open, 0),
      `${formatNumber(rooms.listed, 0)} na lista · ${formatNumber(rooms.hidden, 0)} escondidas · ${formatNumber(rooms.waiting_host, 0)} esperando anfitrião`,
    );
    addStat('Pessoas online', formatNumber(data.people_online, 0), 'anfitriões e convidados conectados agora');
    addStat('Conexões WebSocket', formatNumber(data.connections, 0), 'cada convidado usa dois canais');
    addStat(
      'Tráfego repassado',
      `${formatNumber(traffic.relayed_mb)} MB`,
      'soma desde que subiu; não inclui a lista nem o protocolo',
    );

    let cpuDetail = `média ${formatNumber(cpu.average_percent)}%`;
    if (typeof cpu.limit_percent === 'number') {
      cpuDetail += ` · limite ${formatNumber(cpu.limit_percent)}%`;
    }
    addStat('CPU', `${formatNumber(cpu.now_percent)}%`, cpuDetail);

    let memoryDetail = `pico ${formatNumber(memory.peak_mb)} MB`;
    if (typeof memory.limit_mb === 'number') {
      memoryDetail += ` · limite ${formatNumber(memory.limit_mb)} MB`;
    }
    addStat('Memória', `${formatNumber(memory.now_mb)} MB`, memoryDetail);
    addStat('Recusas', formatNumber(data.refused, 0), 'conexões, consultas e pedidos barrados pelos limites');
  };

  const renderHostings = (data) => {
    const list = document.getElementById('rooms');
    list.replaceChildren();
    const rooms = Array.isArray(data.rooms) ? data.rooms : [];
    document.getElementById('empty').hidden = rooms.length > 0;

    for (const room of rooms) {
      const card = document.createElement('article');
      card.className = 'card room';

      const info = document.createElement('div');
      const name = document.createElement('h3');
      name.textContent = room.name;
      const host = document.createElement('p');
      host.className = 'room-host';
      host.textContent = `hospedada por ${room.host}`;
      info.append(name, host);

      const meta = document.createElement('div');
      meta.className = 'room-meta';

      const people = document.createElement('span');
      people.className = 'badge';
      people.textContent = `${room.people}/${room.capacity} pessoas`;

      const access = document.createElement('span');
      access.className = room.locked ? 'badge locked' : 'badge';
      access.textContent = room.locked ? 'com senha' : 'sem senha';

      const id = document.createElement('span');
      id.className = 'badge id';
      id.textContent = `ID ${room.id}`;

      meta.append(people, access, id);
      card.append(info, meta);
      list.append(card);
    }
  };

  let busy = false;
  const load = async () => {
    if (busy) return;
    busy = true;
    if (refresh) refresh.disabled = true;
    try {
      const response = await fetch(`${apiPath}?format=json`, {
        headers: { Accept: 'application/json' },
        cache: 'no-store',
      });
      if (response.status === 429) {
        throw new Error('Muitas consultas seguidas. Espere um pouco e tente de novo.');
      }
      if (response.status === 503) {
        throw new Error('O servidor está cheio ou ocupado agora. Tente de novo em instantes.');
      }
      if (!response.ok) {
        throw new Error('Não foi possível carregar agora. O servidor pode estar acordando — tente de novo em instantes.');
      }

      let data;
      try {
        data = await response.json();
      } catch {
        throw new Error('Resposta inesperada do servidor.');
      }

      if (view === 'status') renderStatus(data);
      else renderHostings(data);

      clearError();
      const time = new Date().toLocaleTimeString('pt-BR');
      updated.textContent = `Atualizado às ${time} · atualiza sozinho a cada ${refreshSeconds} s`;
    } catch (err) {
      const message = err instanceof TypeError
        ? 'Sem resposta do servidor. Ele pode estar acordando — tente de novo em instantes.'
        : err.message;
      showError(message);
    } finally {
      busy = false;
      if (refresh) refresh.disabled = false;
    }
  };

  if (refresh) refresh.addEventListener('click', load);
  load();
  setInterval(load, refreshSeconds * 1000);
  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) load();
  });
})();
