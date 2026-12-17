package catalog

import "go-it/internal/domain"

func Directions() []domain.Direction {
	return []domain.Direction{
		{
			Slug:        "frontend",
			Title:       "Frontend",
			ShortTitle:  "Front",
			Icon:        "</>",
			Summary:     "Интерфейсы, вёрстка, доступность и состояния кнопок.",
			RoadmapSlug: "frontend",
			CaseSlug:    "frontend",
		},
		{
			Slug:        "backend",
			Title:       "Backend",
			ShortTitle:  "Back",
			Icon:        "Go",
			Summary:     "Обработка ошибок, данные и правила, которые проверяет сервер.",
			RoadmapSlug: "backend",
			CaseSlug:    "backend",
		},
		{
			Slug:        "project-manager",
			Title:       "IT Project Manager",
			ShortTitle:  "PjM",
			Icon:        "PjM",
			Summary:     "Неполные требования, команда с разным пониманием результата.",
			RoadmapSlug: "project-manager",
			CaseSlug:    "project-manager",
		},
		{
			Slug:        "product-manager",
			Title:       "IT Product Manager",
			ShortTitle:  "PM",
			Icon:        "PM",
			Summary:     "Метрики, гипотезы и приоритеты: что делать в первую очередь и почему.",
			RoadmapSlug: "product-manager",
			CaseSlug:    "product-manager",
		},
	}
}

func DirectionBySlug(slug string) (domain.Direction, bool) {
	for _, d := range Directions() {
		if d.Slug == slug {
			return d, true
		}
	}
	return domain.Direction{}, false
}

func SeedMentors() []domain.Mentor {
	return []domain.Mentor{
		{
			Slug:           "daria-backend",
			DisplayName:    "Дарья П.",
			Specialization: "Backend",
			Level:          "2 курс",
			Format:         "онлайн",
			Topics:         "Go, SQL, HTTP, PostgreSQL",
			Description:    "Помогаю пройти первую разработку на Go: разбираем структуры данных, HTTP-маршруты, SQL-запросы и тестирование небольшого сервера.",
		},
		{
			Slug:           "ivan-frontend",
			DisplayName:    "Иван С.",
			Specialization: "Frontend",
			Level:          "3 курс",
			Format:         "онлайн / кампус",
			Topics:         "HTML, CSS, Grid, доступность",
			Description:    "Разбираем адаптивную вёрстку и доступные интерфейсы: семантика, фокус клавиатуры, состояния форм и сетки на реальных примерах.",
		},
		{
			Slug:           "sofia-pm",
			DisplayName:    "София К.",
			Specialization: "IT Project Manager",
			Level:          "2 курс",
			Format:         "онлайн",
			Topics:         "требования, планирование, риски",
			Description:    "Помогаю превратить общую просьбу в понятную задачу: границы MVP, сценарии пользователя, критерии приёмки и план на одну итерацию.",
		},
		{
			Slug:           "artem-qa",
			DisplayName:    "Артём Л.",
			Specialization: "Backend",
			Level:          "4 курс",
			Format:         "онлайн",
			Topics:         "отладка, тесты, логи, HTTP",
			Description:    "Учусь вместе с начинающими находить причину сбоя: читаем логи, воспроизводим сценарий, проверяем API и пишем маленькие HTTP-тесты.",
		},
		{
			Slug:           "marina-frontend",
			DisplayName:    "Марина Л.",
			Specialization: "Frontend",
			Level:          "4 курс",
			Format:         "онлайн",
			Topics:         "JavaScript, HTMX, интерфейсные состояния",
			Description:    "Разбираю взаимодействие пользователя с интерфейсом: события, асинхронные действия, загрузку, ошибки и защиту от повторной отправки.",
		},
		{
			Slug:           "elena-product",
			DisplayName:    "Елена В.",
			Specialization: "IT Product Manager",
			Level:          "выпускница",
			Format:         "онлайн / кампус",
			Topics:         "product discovery, метрики, roadmap",
			Description:    "Помогаю проверить гипотезу до разработки: провожу короткие интервью, формулируем метрики и собираем roadmap вокруг реальной потребности.",
		},
	}
}

func SeedVolunteerTasks() []domain.VolunteerTask {
	return []domain.VolunteerTask{
		{
			Slug:           "nko-landing",
			Title:          "Лендинг для социального центра",
			Organization:   "Демо-НКО",
			Category:       "website",
			Skills:         "HTML, CSS",
			Scale:          "небольшой объём",
			Description:    "Нужна адаптивная страница для социального центра: кратко рассказать о помощи жителям, показать два-три направления работы и оставить понятный способ связи.",
			ExpectedResult: "Адаптивный лендинг с заголовком, описанием центра, карточками направлений помощи, расписанием и ссылками на контакты.",
		},
		{
			Slug:           "school-roadmap",
			Title:          "Оформить памятку «С чего начать в IT»",
			Organization:   "Образовательный кружок",
			Category:       "content",
			Skills:         "Markdown, структурирование текста",
			Scale:          "2–3 часа",
			Description:    "Собрать понятную памятку для школьников из 6–8 классов: с чего начать, чем отличаются направления и как составить небольшой план на две недели.",
			ExpectedResult: "Markdown-файл с 4 направлениями, минимумом базовых терминов, этапами на две недели и проверенными ссылками.",
		},
		{
			Slug:           "library-form",
			Title:          "Форма записи на консультацию",
			Organization:   "Городская библиотека (демо)",
			Category:       "website",
			Skills:         "HTML-формы, валидация",
			Scale:          "небольшой объём",
			Description:    "Нужна форма записи на консультацию в библиотеке: имя читателя, удобный способ связи, тема вопроса и предпочитаемый формат встречи.",
			ExpectedResult: "Форма с постоянными подписью и подсказкой, понятными текстами ошибок и подтверждением успешной записи.",
		},
		{
			Slug:           "club-a11y",
			Title:          "Проверить контраст афиши кружка",
			Organization:   "Студенческий клуб",
			Category:       "design",
			Skills:         "контраст, читаемость",
			Scale:          "1 час",
			Description:    "Проверить афишу мероприятия на контраст и читаемость на телефоне: заголовок, дата, место, кнопка записи и цветовые акценты.",
			ExpectedResult: "Короткий аудит с минимумом из 5 замечаний, коэффициентами контраста и одним исправленным примером макета.",
		},
		{
			Slug:           "museum-guide",
			Title:          "Цифровой гид для школьной экскурсии",
			Organization:   "Музей технологий",
			Category:       "content",
			Skills:         "структура, мобильный текст",
			Scale:          "3–4 часа",
			Description:    "Подготовить мобильную страничку для краткой экскурсии: 5 экспонатов, короткие объяснения и практическое задание для каждого.",
			ExpectedResult: "Страница с навигацией по экспонатам, текстом до 120 слов на раздел и мини-квизом из 3 вопросов.",
		},
		{
			Slug:           "helpdesk-checklist",
			Title:          "Памятка для волонтёра поддержки",
			Organization:   "Центр помощи студентам",
			Category:       "operations",
			Skills:         "текст, структура, empathy",
			Scale:          "2 часа",
			Description:    "Составить чеклист, который поможет волонтёрам корректно принимать обращения и не терять важные детали.",
			ExpectedResult: "Памятка из 5 разделов: первая реакция, уточнение, эскалация, контроль и закрытие обращения.",
		},
		{
			Slug:           "event-dashboard",
			Title:          "Таблица регистрации на субботник",
			Organization:   "Городской эко-клуб",
			Category:       "data",
			Skills:         "таблицы, формулы, чистка данных",
			Scale:          "небольшой объём",
			Description:    "Организовать записи участников субботника в таблице: статус подтверждения, район, размеры перчаток и доступные смены.",
			ExpectedResult: "Чистая таблица с выпадающими статусами, сводкой по сменам и формулой подсчёта свободных мест.",
		},
		{
			Slug:           "library-accessibility",
			Title:          "Аудит доступности страницы мероприятий",
			Organization:   "Городская библиотека",
			Category:       "a11y",
			Skills:         "доступность, клавиатура, контраст",
			Scale:          "2–3 часа",
			Description:    "Проверить страницу афишы с клавиатуры и скринридером: заголовки, фокус, подписи фильтров, контраст и понятные ссылки.",
			ExpectedResult: "Чеклист с минимумом 10 проверок, найденными дефектами и приоритетами исправления.",
		},
	}
}
