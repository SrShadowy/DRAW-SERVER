// A página nasce no tema escuro; só troca para o claro se a pessoa escolheu antes.
(() => {
  const root = document.documentElement;
  const key = 'draw_server_theme';
  const apply = (theme) => {
    if (theme === 'light') root.dataset.theme = 'light';
    else delete root.dataset.theme;
  };

  try {
    if (localStorage.getItem(key) === 'light') apply('light');
  } catch { /* armazenamento bloqueado */ }

  document.addEventListener('DOMContentLoaded', () => {
    const button = document.getElementById('theme');
    if (!button) return;
    button.addEventListener('click', () => {
      const next = root.dataset.theme === 'light' ? 'dark' : 'light';
      apply(next);
      try {
        localStorage.setItem(key, next);
      } catch { /* armazenamento bloqueado */ }
    });
  });
})();
