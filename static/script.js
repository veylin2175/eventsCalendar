const API_BASE = 'http://localhost:8080';

class EventsCalendar {
    constructor() {
        this.userId = localStorage.getItem('userId');
        this.currentFilter = 'day';
        this.init();
    }

    init() {
        this.bindEvents();
        this.updateUserIdDisplay();
        if (this.userId) {
            this.loadEvents();
        }
    }

    bindEvents() {
        // Создание пользователя
        document.getElementById('createUserBtn').addEventListener('click', () => this.createUser());

        // Создание события
        document.getElementById('createEventForm').addEventListener('submit', (e) => {
            e.preventDefault();
            this.createEvent();
        });

        // Фильтры событий
        document.querySelectorAll('.filter-btn').forEach(btn => {
            btn.addEventListener('click', (e) => this.changeFilter(e));
        });

        // Модальное окно
        document.getElementById('modalOkBtn').addEventListener('click', () => {
            document.getElementById('modal').style.display = 'none';
        });
    }

    async createUser() {
        try {
            const response = await fetch(`${API_BASE}/create_user`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({})
            });

            if (!response.ok) {
                throw new Error('Ошибка создания пользователя');
            }

            const data = await response.json();
            this.userId = data.user_id;
            localStorage.setItem('userId', this.userId);
            this.updateUserIdDisplay();
            this.showModal(data.user_id);
            this.loadEvents();

        } catch (error) {
            console.error('Error creating user:', error);
            alert('Ошибка при создании пользователя');
        }
    }

    async createEvent() {
        if (!this.userId) {
            alert('Сначала создайте пользователя');
            return;
        }

        const date = document.getElementById('eventDate').value;
        const text = document.getElementById('eventText').value;

        if (!date || !text) {
            alert('Заполните все поля');
            return;
        }

        try {
            const response = await fetch(`${API_BASE}/create_event`, {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({
                    user_id: parseInt(this.userId),
                    date: date,
                    text: text
                })
            });

            if (!response.ok) {
                throw new Error('Ошибка создания события');
            }

            const data = await response.json();
            alert('Событие создано! ID: ' + data.event_id);
            document.getElementById('createEventForm').reset();
            this.loadEvents();

        } catch (error) {
            console.error('Error creating event:', error);
            alert('Ошибка при создании события');
        }
    }

    async loadEvents() {
        if (!this.userId) return;

        let endpoint;
        const today = new Date().toISOString().split('T')[0];

        switch (this.currentFilter) {
            case 'day':
                endpoint = '/events_for_day';
                break;
            case 'week':
                endpoint = '/events_for_week';
                break;
            case 'month':
                endpoint = '/events_for_month';
                break;
        }

        try {
            const url = new URL(`${API_BASE}${endpoint}`);
            url.searchParams.append('user_id', this.userId);
            url.searchParams.append('date', today);

            const response = await fetch(url, {
                method: 'GET',
                headers: {
                    'Accept': 'application/json',
                }
            });

            if (!response.ok) {
                throw new Error('Ошибка загрузки событий');
            }

            const data = await response.json();
            this.displayEvents(data.events);

        } catch (error) {
            console.error('Error loading events:', error);
            alert('Ошибка при загрузке событий');
        }
    }

    displayEvents(events) {
        const eventsList = document.getElementById('eventsList');

        if (!events || events.length === 0) {
            eventsList.innerHTML = '<p class="no-events">Событий нет</p>';
            return;
        }

        eventsList.innerHTML = events.map(event => `
            <div class="event-card">
                <div class="event-date">${event.date}</div>
                <div class="event-text">${event.text}</div>
            </div>
        `).join('');
    }

    changeFilter(event) {
        const filter = event.target.dataset.filter;

        // Обновляем активную кнопку
        document.querySelectorAll('.filter-btn').forEach(btn => {
            btn.classList.remove('active');
        });
        event.target.classList.add('active');

        this.currentFilter = filter;
        this.loadEvents();
    }

    updateUserIdDisplay() {
        const display = document.getElementById('userIdDisplay');
        display.textContent = this.userId ? `User ID: ${this.userId}` : 'User ID: Не создан';
    }

    showModal(userId) {
        document.getElementById('modalUserId').textContent = userId;
        document.getElementById('modal').style.display = 'flex';
    }
}

// Инициализация при загрузке страницы
document.addEventListener('DOMContentLoaded', () => {
    new EventsCalendar();
});