const API = '/api';

let token = localStorage.getItem('token') || '';
let currentUser = localStorage.getItem('username') || '';

// ── Bootstrap ──────────────────────────────────────────────
window.addEventListener('DOMContentLoaded', () => {
  if (token) {
    showMain();
    loadGames();
  } else {
    showAuth();
  }
});

// ── Screens ────────────────────────────────────────────────
function showAuth() {
  document.getElementById('auth-screen').classList.remove('hidden');
  document.getElementById('main-screen').classList.add('hidden');
}

function showMain() {
  document.getElementById('auth-screen').classList.add('hidden');
  document.getElementById('main-screen').classList.remove('hidden');
  document.getElementById('username-label').textContent = currentUser;
}

// ── Auth tabs ──────────────────────────────────────────────
function switchTab(tab) {
  document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
  event.target.classList.add('active');
  document.getElementById('login-form').classList.toggle('hidden', tab !== 'login');
  document.getElementById('register-form').classList.toggle('hidden', tab !== 'register');
  hideError('auth-error');
}

// ── Register ───────────────────────────────────────────────
async function register(e) {
  e.preventDefault();
  hideError('auth-error');
  const username = document.getElementById('reg-username').value.trim();
  const password = document.getElementById('reg-password').value;

  try {
    const res = await fetch(`${API}/register`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });

    if (!res.ok) {
      const msg = await res.text();
      return showError('auth-error', msg || 'Ошибка регистрации');
    }

    const data = await res.json();
    saveSession(data);
    showMain();
    loadGames();
  } catch {
    showError('auth-error', 'Нет связи с сервером');
  }
}

// ── Login ──────────────────────────────────────────────────
async function login(e) {
  e.preventDefault();
  hideError('auth-error');
  const username = document.getElementById('login-username').value.trim();
  const password = document.getElementById('login-password').value;

  try {
    const res = await fetch(`${API}/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password }),
    });

    if (!res.ok) {
      const msg = await res.text();
      return showError('auth-error', msg || 'Неверный логин или пароль');
    }

    const data = await res.json();
    saveSession(data);
    showMain();
    loadGames();
  } catch {
    showError('auth-error', 'Нет связи с сервером');
  }
}

// ── Logout ─────────────────────────────────────────────────
function logout() {
  token = '';
  currentUser = '';
  localStorage.removeItem('token');
  localStorage.removeItem('username');
  showAuth();
}

// ── Games ──────────────────────────────────────────────────
async function loadGames() {
  const loading = document.getElementById('games-loading');
  const list    = document.getElementById('games-list');
  const empty   = document.getElementById('games-empty');

  loading.classList.remove('hidden');
  list.classList.add('hidden');
  empty.classList.add('hidden');
  hideError('games-error');

  try {
    const res = await fetch(`${API}/game`, {
      headers: { 'Authorization': `Bearer ${token}` },
    });

    if (!res.ok) {
      loading.classList.add('hidden');
      return showError('games-error', 'Не удалось загрузить список');
    }

    const games = await res.json();
    loading.classList.add('hidden');

    if (!games || games.length === 0) {
      empty.classList.remove('hidden');
      return;
    }

    list.innerHTML = games.map(gameCard).join('');
    list.classList.remove('hidden');
  } catch {
    loading.classList.add('hidden');
    showError('games-error', 'Нет связи с сервером');
  }
}

async function addGame(e) {
  e.preventDefault();
  hideError('add-error');
  const url = document.getElementById('game-url').value.trim();
  const btn = e.target.querySelector('button[type="submit"]');

  btn.disabled = true;
  btn.textContent = 'Добавление...';

  try {
    const res = await fetch(`${API}/game`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`,
      },
      body: JSON.stringify({ url }),
    });

    if (!res.ok) {
      const msg = await res.text();
      return showError('add-error', msg || 'Не удалось добавить игру');
    }

    document.getElementById('game-url').value = '';
    loadGames();
  } catch {
    showError('add-error', 'Нет связи с сервером');
  } finally {
    btn.disabled = false;
    btn.textContent = 'Добавить';
  }
}

async function deleteGame(id) {
  if (!confirm('Удалить игру из списка?')) return;

  try {
    const res = await fetch(`${API}/game/${id}`, {
      method: 'DELETE',
      headers: { 'Authorization': `Bearer ${token}` },
    });

    if (!res.ok) {
      const msg = await res.text();
      return alert('Ошибка: ' + (msg || 'не удалось удалить'));
    }

    loadGames();
  } catch {
    alert('Нет связи с сервером');
  }
}

// ── Helpers ────────────────────────────────────────────────
function gameCard(g) {
  const discount = g.discount > 0
    ? `<span class="badge badge-discount">-${g.discount}%</span>`
    : '';
  const rating = g.rating > 0
    ? `<span class="badge badge-rating">★ ${g.rating}</span>`
    : '';
  const price = g.price
    ? `<span class="badge badge-price">${g.price}</span>`
    : '';

  return `
    <div class="game-card">
      <div class="game-card-title">${escHtml(g.name || 'Без названия')}</div>
      <div class="game-card-meta">${price}${discount}${rating}</div>
      <div class="game-card-footer">
        <a class="game-card-link" href="${escHtml(g.url)}" target="_blank" rel="noopener">Steam →</a>
        <button class="btn-danger" onclick="deleteGame(${g.id})">Удалить</button>
      </div>
    </div>`;
}

function saveSession(data) {
  token = data.token || '';
  currentUser = data.username || '';
  localStorage.setItem('token', token);
  localStorage.setItem('username', currentUser);
}

function showError(id, msg) {
  const el = document.getElementById(id);
  el.textContent = msg;
  el.classList.remove('hidden');
}

function hideError(id) {
  document.getElementById(id).classList.add('hidden');
}

function escHtml(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');
}
