# Сознательный гражданин - Бэкенд

Go-сервер для обработки заявок граждан.

Технологии

- Go 1.21 — язык программирования
- Gin — веб-фреймворк
- PostgreSQL + PostGIS — база данных с поддержкой геоданных
- JWT — аутентификация
- bcrypt — хеширование паролей
- SMTP — отправка email (Яндекс.Почта)

API Эндпоинты
Публичные маршруты
Метод	Эндпоинт	Описание
POST	/api/v1/auth/register	Регистрация
POST	/api/v1/auth/login	Вход
POST	/api/v1/auth/forgot-password	Запрос кода восстановления
POST	/api/v1/auth/verify-reset-code	Проверка кода
POST	/api/v1/auth/reset-password	Сброс пароля
GET	/api/v1/rubrics	Список рубрик
GET	/api/v1/incidents/public	Активные заявки (публичные)
Защищённые маршруты (требуют JWT)
Метод	Эндпоинт	Описание
GET	/api/v1/profile	Получить профиль
PUT	/api/v1/profile	Обновить профиль
POST	/api/v1/upload/avatar	Загрузить аватар
DELETE	/api/v1/upload/avatar	Удалить аватар
POST	/api/v1/upload/photo	Загрузить фото инцидента
POST	/api/v1/incidents	Создать заявку
GET	/api/v1/incidents/my	Свои заявки
GET	/api/v1/incidents/:id	Детали заявки
PUT	/api/v1/incidents/:id/status	Изменить статус
Админские маршруты (требуют роль admin)
Метод	Эндпоинт	Описание
GET	/api/v1/admin/incidents	Все заявки
PUT	/api/v1/admin/incidents/:id/status	Изменить статус любой заявки
База данных
Таблицы
users	Пользователи (логин, email, пароль, роль, адрес)
incidents	Заявки (заголовок, описание, статус, координаты)
rubrics	Рубрики (парковка, просроченные товары)
photos	Фотографии заявок
password_resets	Коды восстановления пароля (хэшированные)
Статусы заявок
Статус	Значение
active	Активна
in_progress	В работе
resolved	Решена (финальный)
rejected	Отклонена (финальный)

Безопасность
Пароли хранятся в хэшированном виде (bcrypt)

JWT токены с истечением (24 часа)

Коды восстановления хранятся в виде bcrypt хэшей

CORS настроен для безопасного кросс-доменного взаимодействия

Email уведомления
Восстановление пароля: отправка 6-значного кода

Используется SMTP Яндекс.Почты

Требуется пароль приложения (не основной пароль)

Геоданные
Используется PostgreSQL + PostGIS

Координаты хранятся в формате POINT(longitude latitude)

Функции: ST_MakePoint, ST_X, ST_Y

