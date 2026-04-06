-- Включаем расширение PostGIS для геоданных
CREATE EXTENSION IF NOT EXISTS postgis;

-- =====================================================
-- Таблица: users (пользователи)
-- =====================================================
DROP TABLE IF EXISTS users CASCADE;

CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    login VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL UNIQUE,
    password_hash VARCHAR(60) NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'user',
    first_name VARCHAR(50),
    last_name VARCHAR(50),
    patronymic VARCHAR(50),
    phone VARCHAR(20),
    city VARCHAR(100) NOT NULL DEFAULT 'Самара',
    avatar_url VARCHAR(500),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_role CHECK (role IN ('user', 'admin'))
);

-- Комментарии к таблице users
COMMENT ON TABLE users IS 'Пользователи приложения';
COMMENT ON COLUMN users.role IS 'Роль пользователя: user - обычный, admin - администратор';

-- =====================================================
-- Таблица: rubrics (рубрики заявок)
-- =====================================================
DROP TABLE IF EXISTS rubrics CASCADE;

CREATE TABLE rubrics (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    responsible_authority VARCHAR(100),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Начальные рубрики
INSERT INTO rubrics (name, responsible_authority) VALUES 
('Нарушение правил парковки', 'ГИБДД'),
('Просроченные продукты', 'Роспотребнадзор'),
('Ямы на дорогах', 'ГИБДД'),
('Незаконная свалка', 'Роспотребнадзор');

-- =====================================================
-- Таблица: incidents (заявки/инциденты)
-- =====================================================
DROP TABLE IF EXISTS incidents CASCADE;

CREATE TABLE incidents (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rubric_id INTEGER REFERENCES rubrics(id) ON DELETE SET NULL,
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL,
    location GEOMETRY(POINT, 4326),
    address_text VARCHAR(500),
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT check_status CHECK (status IN ('active', 'in_progress', 'resolved', 'rejected'))
);

-- Индексы для быстрого поиска
CREATE INDEX idx_incidents_location ON incidents USING GIST (location);
CREATE INDEX idx_incidents_user_id ON incidents(user_id);
CREATE INDEX idx_incidents_status ON incidents(status);
CREATE INDEX idx_incidents_created ON incidents(created_at);

-- Комментарии
COMMENT ON TABLE incidents IS 'Заявки пользователей о проблемах';
COMMENT ON COLUMN incidents.status IS 'Статус: active - активна, in_progress - в работе, resolved - решена, rejected - отклонена';

-- =====================================================
-- Таблица: photos (фотографии к заявкам)
-- =====================================================
DROP TABLE IF EXISTS photos CASCADE;

CREATE TABLE photos (
    id SERIAL PRIMARY KEY,
    incident_id INTEGER NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    photo_url VARCHAR(500) NOT NULL,
    is_main BOOLEAN DEFAULT FALSE,
    uploaded_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_photos_incident_id ON photos(incident_id);

-- =====================================================
-- Таблица: drafts (черновики заявок)
-- =====================================================
DROP TABLE IF EXISTS drafts CASCADE;

CREATE TABLE drafts (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rubric_id INTEGER REFERENCES rubrics(id) ON DELETE SET NULL,
    draft_data JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_drafts_user_id ON drafts(user_id);

-- =====================================================
-- Таблица: notifications (уведомления)
-- =====================================================
DROP TABLE IF EXISTS notifications CASCADE;

CREATE TABLE notifications (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255),
    message TEXT,
    is_read BOOLEAN DEFAULT FALSE,
    type VARCHAR(50),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_notifications_user_id ON notifications(user_id);
CREATE INDEX idx_notifications_is_read ON notifications(is_read);

-- =====================================================
-- Функция для автоматического обновления updated_at
-- =====================================================
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- =====================================================
-- Триггеры для автоматического обновления updated_at
-- =====================================================

-- Триггер для users
DROP TRIGGER IF EXISTS update_users_updated_at ON users;
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Триггер для incidents
DROP TRIGGER IF EXISTS update_incidents_updated_at ON incidents;
CREATE TRIGGER update_incidents_updated_at
    BEFORE UPDATE ON incidents
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Триггер для drafts
DROP TRIGGER IF EXISTS update_drafts_updated_at ON drafts;
CREATE TRIGGER update_drafts_updated_at
    BEFORE UPDATE ON drafts
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- =====================================================
-- Создание администратора (пароль нужно будет заменить!)
-- ВНИМАНИЕ: Пароль временный, нужно сменить при первом входе
-- =====================================================
-- Пароль: AdminSuperSecurePassword2024!@#$% (временно)
-- В реальном проекте пароль должен быть в .env или конфиге
DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM users WHERE login = 'Admin') THEN
        INSERT INTO users (login, email, password_hash, role, city)
        VALUES (
            'Admin',
            'admin@system.local',
            '$2a$10$o2c.vc0AvBOKyv251YyejuZGssNqyvYJ8Fz45IgFupwQNymKp9yjG',
            'admin',
            'Самара'
        );
    END IF;
END
$$;

-- =====================================================
-- Проверка создания таблиц
-- =====================================================
SELECT 'База данных успешно создана!' as "Статус";
SELECT table_name 
FROM information_schema.tables 
WHERE table_schema = 'public' 
ORDER BY table_name;

-- =====================================================
-- Примеры тестовых данных (опционально)
-- =====================================================

-- Добавление тестового пользователя (пароль: test123)
-- ВНИМАНИЕ: Закомментировано, раскомментируйте если нужны тестовые данные
/*
INSERT INTO users (login, email, password_hash, first_name, last_name, city)
VALUES (
    'testuser',
    'test@example.com',
    '$2a$10$YourTestHashHere', -- замените на реальный хеш
    'Тест',
    'Тестов',
    'Самара'
);
*/
