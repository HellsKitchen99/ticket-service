const statusLabels = new Map([
  ['new', 'Новая'],
  ['in_progress', 'В работе'],
  ['completed', 'Выполнена']
]);

const nextStatuses = new Map([
  ['new', 'in_progress'],
  ['in_progress', 'completed']
]);

const statusLabel = (status) => statusLabels.get(status) ?? status;
const element = (id) => document.getElementById(id);
const formData = (form) => Object.fromEntries(new FormData(form));

function describeTicket(ticket) {
  return [
    `Заявка № ${ticket.id}`,
    `Комната: ${ticket.room}`,
    `Статус: ${statusLabel(ticket.status)}`,
    `Создана: ${new Date(ticket.created_at).toLocaleString('ru-RU')}`,
    `Описание: ${ticket.description}`
  ].join('\n');
}

class ApiClient {
  #token = null;

  register(credentials) {
    return this.post('/auth/register', credentials);
  }

  async login(credentials) {
    const response = await this.#request('/auth/login', 'POST', credentials);
    this.#token = response.access_token;
    return this.#request('/auth/me');
  }

  logout() {
    this.#token = null;
  }

  get(path) {
    return this.#request(path);
  }

  post(path, body) {
    return this.#request(path, 'POST', body);
  }

  patch(path, body) {
    return this.#request(path, 'PATCH', body);
  }

  async #request(path, method = 'GET', body) {
    const headers = {};
    const options = { method, headers };
    if (this.#token) headers.Authorization = `Bearer ${this.#token}`;

    if (body !== undefined) {
      headers['Content-Type'] = 'application/json';
      options.body = JSON.stringify(body);
    }

    const response = await fetch(path, options);
    const data = await response.json().catch(() => null);
    if (!response.ok) {
      if (response.status === 401) {
        throw new Error(path === '/auth/login'
          ? 'Неверный логин или пароль.'
          : 'Войдите снова, чтобы продолжить.');
      }
      throw new Error(data?.error ?? `Ошибка запроса (${response.status}).`);
    }

    return data;
  }
}

// Repository: кабинеты работают с заявками через методы этого класса.
class TicketRepository extends EventTarget {
  #api;

  constructor(api) {
    super();
    this.#api = api;
  }

  create(ticket) {
    return this.#api.post('/student/tickets', ticket);
  }

  list(filters) {
    const params = new URLSearchParams(filters);
    return this.#api.get(`/commandant/tickets?${params}`);
  }

  getByID(id) {
    return this.#api.get(`/commandant/tickets/${id}`);
  }

  listOwn(filters) {
    const params = new URLSearchParams(filters);
    return this.#api.get(`/student/tickets?${params}`);
  }

  getOwn(id) {
    return this.#api.get(`/student/tickets/${id}`);
  }

  async updateStatus(id, status) {
    const updated = await this.#api.patch(`/commandant/tickets/${id}/status`, { status });
    this.dispatchEvent(new CustomEvent('status-updated', { detail: updated }));
    return updated;
  }
}

// Template Method: порядок открытия и закрытия задаёт базовый класс.
class Dashboard {
  #root;
  #session = null;

  constructor(root) {
    this.#root = root;
  }

  async show() {
    const session = Symbol();
    this.#session = session;
    await this.onOpen(session);
    if (this.isCurrent(session)) this.#root.hidden = false;
  }

  hide() {
    this.#session = null;
    this.#root.hidden = true;
    this.onClose();
  }

  get session() {
    return this.#session;
  }

  isCurrent(session) {
    return session !== null && this.#session === session;
  }

  onOpen() {}
  onClose() {}
}

class StudentDashboard extends Dashboard {
  #repository;
  #form;
  #button;
  #result;
  #filters = element('student-filters');
  #list = element('student-tickets');
  #listMessage = element('student-list-message');
  #details = element('student-ticket-details');
  #listRequest = 0;
  #detailsRequest = 0;

  constructor(repository) {
    super(element('student-dashboard'));
    this.#repository = repository;
    this.#form = element('ticket-form');
    this.#button = this.#form.querySelector('button');
    this.#result = element('ticket-result');
    this.#form.addEventListener('submit', (event) => this.#submit(event));
    this.#filters.addEventListener('submit', (event) => {
      event.preventDefault();
      this.#detailsRequest++;
      this.#details.hidden = true;
      void this.#loadOwn(this.session);
    });
  }

  onOpen(session) {
    this.#button.disabled = false;
    this.#filters.reset();
    return this.#loadOwn(session);
  }

  onClose() {
    this.#form.reset();
    this.#result.textContent = '';
    this.#list.replaceChildren();
    this.#listMessage.textContent = '';
    this.#details.hidden = true;
    this.#details.textContent = '';
  }

  async #loadOwn(session) {
    const request = ++this.#listRequest;
    this.#listMessage.textContent = 'Загружаем заявки…';

    try {
      const tickets = await this.#repository.listOwn(formData(this.#filters));
      if (!this.isCurrent(session) || request !== this.#listRequest) return;

      this.#list.replaceChildren();
      for (const ticket of tickets) {
        const item = document.createElement('li');
        const button = document.createElement('button');
        button.type = 'button';
        button.textContent = `№ ${ticket.id} — ${ticket.description} (${statusLabel(ticket.status)})`;
        button.addEventListener('click', () => this.#openOwn(ticket.id, session));
        item.append(button);
        this.#list.append(item);
      }
      this.#listMessage.textContent = tickets.length ? '' : 'Заявки не найдены.';
    } catch (error) {
      if (!this.isCurrent(session) || request !== this.#listRequest) return;
      this.#list.replaceChildren();
      this.#listMessage.textContent = error.message;
    }
  }

  async #openOwn(id, session) {
    if (!this.isCurrent(session)) return;
    const request = ++this.#detailsRequest;
    this.#details.hidden = false;
    this.#details.textContent = 'Загружаем заявку…';

    try {
      const ticket = await this.#repository.getOwn(id);
      if (this.isCurrent(session) && request === this.#detailsRequest) {
        this.#details.textContent = describeTicket(ticket);
      }
    } catch (error) {
      if (this.isCurrent(session) && request === this.#detailsRequest) {
        this.#details.textContent = error.message;
      }
    }
  }

  async #submit(event) {
    event.preventDefault();
    const session = this.session;
    if (!this.isCurrent(session) || this.#button.disabled) return;

    this.#button.disabled = true;
    this.#result.textContent = 'Отправляем заявку…';

    try {
      const ticket = await this.#repository.create(formData(this.#form));
      if (!this.isCurrent(session)) return;
      this.#form.reset();
      this.#result.textContent = `Заявка № ${ticket.id} зарегистрирована. Статус: «Новая».`;
      await this.#loadOwn(session);
    } catch (error) {
      if (this.isCurrent(session)) this.#result.textContent = error.message;
    } finally {
      if (this.isCurrent(session)) this.#button.disabled = false;
    }
  }
}

class TicketStatusView {
  #details = element('ticket-details');
  #form = element('ticket-status-form');
  #message = element('ticket-status-message');

  get form() {
    return this.#form;
  }

  clear() {
    this.#details.hidden = true;
    this.#form.hidden = true;
    this.#message.textContent = '';
  }

  showDetails(text) {
    this.#details.textContent = text;
    this.#details.hidden = false;
  }

  render(ticket) {
    this.showDetails([
      `Заявка № ${ticket.id}`,
      `Комната: ${ticket.room}`,
      `Автор: ${ticket.student_id}`,
      `Статус: ${statusLabel(ticket.status)}`,
      `Создана: ${new Date(ticket.created_at).toLocaleString('ru-RU')}`,
      `Описание: ${ticket.description}`
    ].join('\n'));

    const next = nextStatuses.get(ticket.status);
    const select = this.#form.elements.status;
    select.replaceChildren();
    if (next) select.add(new Option(statusLabel(next), next));
    this.#form.hidden = !next;
  }

  showMessage(text) {
    this.#message.textContent = text;
  }
}

class CommandantDashboard extends Dashboard {
  #repository;
  #view = new TicketStatusView();
  #filters = element('ticket-filters');
  #listMessage = element('ticket-list-message');
  #rows = element('ticket-rows');
  #selectedTicket = null;
  #listRequest = 0;
  #detailsRequest = 0;

  constructor(repository) {
    super(element('tickets'));
    this.#repository = repository;

    this.#filters.addEventListener('submit', (event) => {
      event.preventDefault();
      this.#clearDetails();
      void this.#loadTickets(this.session);
    });
    this.#view.form.addEventListener('submit', (event) => this.#saveStatus(event));

    // Observer: после успешного сохранения список обновляется по событию.
    repository.addEventListener('status-updated', () => {
      if (this.isCurrent(this.session)) void this.#loadTickets(this.session);
    });
  }

  onOpen(session) {
    this.#filters.reset();
    this.#view.form.querySelector('button').disabled = false;
    return this.#loadTickets(session);
  }

  onClose() {
    this.#rows.replaceChildren();
    this.#showListMessage('');
    this.#clearDetails();
  }

  #clearDetails() {
    this.#detailsRequest++;
    this.#selectedTicket = null;
    this.#view.clear();
  }

  #showListMessage(message) {
    this.#listMessage.textContent = message;
    this.#listMessage.hidden = !message;
  }

  async #loadTickets(session) {
    if (!this.isCurrent(session)) return;

    const request = ++this.#listRequest;
    this.#showListMessage('Загружаем заявки…');

    try {
      const tickets = await this.#repository.list(formData(this.#filters));
      if (!this.isCurrent(session) || request !== this.#listRequest) return;

      this.#rows.replaceChildren();
      for (const ticket of tickets) this.#appendTicket(ticket, session);
      this.#showListMessage(tickets.length ? '' : 'Заявки не найдены.');
    } catch (error) {
      if (!this.isCurrent(session) || request !== this.#listRequest) return;
      this.#rows.replaceChildren();
      this.#showListMessage(error.message);
    }
  }

  #appendTicket(ticket, session) {
    const row = this.#rows.insertRow();
    const button = document.createElement('button');
    button.type = 'button';
    button.textContent = `№ ${ticket.id}`;
    button.addEventListener('click', () => this.#openTicket(ticket.id, session));
    row.insertCell().append(button);
    row.insertCell().textContent = ticket.room;
    row.insertCell().textContent = ticket.description;

    const status = document.createElement('span');
    status.className = 'status';
    status.textContent = statusLabel(ticket.status);
    status.dataset.status = status.textContent;
    row.insertCell().append(status);
  }

  #isCurrentDetails(session, request) {
    return this.isCurrent(session) && request === this.#detailsRequest;
  }

  async #openTicket(id, session) {
    if (!this.isCurrent(session)) return;

    this.#clearDetails();
    const request = this.#detailsRequest;
    this.#view.showDetails('Загружаем заявку…');

    try {
      const ticket = await this.#repository.getByID(id);
      if (!this.#isCurrentDetails(session, request)) return;
      this.#selectedTicket = ticket;
      this.#view.render(ticket);
    } catch (error) {
      if (this.#isCurrentDetails(session, request)) this.#view.showDetails(error.message);
    }
  }

  async #saveStatus(event) {
    event.preventDefault();

    const session = this.session;
    const request = this.#detailsRequest;
    const form = this.#view.form;
    const button = form.querySelector('button');
    if (!this.isCurrent(session) || !this.#selectedTicket || button.disabled) return;

    button.disabled = true;
    this.#view.showMessage('Сохраняем статус…');

    try {
      const updated = await this.#repository.updateStatus(
        this.#selectedTicket.id,
        form.elements.status.value
      );
      if (!this.#isCurrentDetails(session, request)) return;

      this.#selectedTicket = updated;
      this.#view.render(updated);
      this.#view.showMessage('Статус заявки обновлён.');
    } catch (error) {
      if (this.#isCurrentDetails(session, request)) this.#view.showMessage(error.message);
    } finally {
      if (this.isCurrent(session)) button.disabled = false;
    }
  }
}

class AuthController {
  #api;
  #dashboards;
  #activeDashboard = null;
  #form = element('login-form');
  #loginPanel = element('login-panel');
  #accountPanel = element('account-panel');
  #profile = element('profile');
  #error = element('error');
  #registerForm = element('register-form');
  #registerMessage = element('register-message');

  constructor(api, dashboards) {
    this.#api = api;
    this.#dashboards = dashboards;
    this.#form.addEventListener('submit', (event) => this.#login(event));
    this.#registerForm.addEventListener('submit', (event) => this.#register(event));
    element('logout').addEventListener('click', () => this.#logout());
  }

  async #register(event) {
    event.preventDefault();
    const button = this.#registerForm.querySelector('button');
    const loginButton = this.#form.querySelector('button');
    if (button.disabled || loginButton.disabled) return;

    button.disabled = true;
    loginButton.disabled = true;
    this.#registerMessage.textContent = 'Создаём учётную запись…';
    const credentials = formData(this.#registerForm);

    try {
      await this.#api.register(credentials);
      this.#registerForm.reset();
      this.#form.elements.login.value = credentials.login.trim().toLowerCase();
      this.#form.elements.password.focus();
      this.#registerMessage.textContent = 'Учётная запись создана. Войдите со своим паролем.';
    } catch (error) {
      this.#registerMessage.textContent = error.message;
    } finally {
      button.disabled = false;
      loginButton.disabled = false;
    }
  }

  async #login(event) {
    event.preventDefault();
    const button = this.#form.querySelector('button');
    if (button.disabled) return;

    button.disabled = true;
    this.#error.hidden = true;

    try {
      const user = await this.#api.login(formData(this.#form));
      const role = this.#dashboards.get(user.role);
      if (!role) throw new Error('Для этой роли кабинет недоступен.');

      this.#activeDashboard = role.dashboard;
      await this.#activeDashboard.show();
      this.#profile.textContent = `${user.login} · ${role.label}`;
      this.#form.reset();
      this.#loginPanel.hidden = true;
      this.#accountPanel.hidden = false;
    } catch (error) {
      this.#logout();
      this.#error.textContent = error.message;
      this.#error.hidden = false;
    } finally {
      button.disabled = false;
    }
  }

  #logout() {
    this.#api.logout();
    this.#activeDashboard?.hide();
    this.#activeDashboard = null;
    this.#profile.textContent = '';
    this.#accountPanel.hidden = true;
    this.#loginPanel.hidden = false;
    this.#form.elements.login.focus();
  }
}

const api = new ApiClient();
const repository = new TicketRepository(api);
new AuthController(api, new Map([
  ['student', { label: 'Студент', dashboard: new StudentDashboard(repository) }],
  ['commandant', { label: 'Комендант', dashboard: new CommandantDashboard(repository) }]
]));