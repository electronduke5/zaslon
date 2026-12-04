"use strict";

// Zaslon panel. Talks to the local Zaslon over /api; every value from it is
// escaped before it goes into the page (custom app names come from config.yaml).

const L = {
  ru: {
    overview: "Обзор", apps: "Приложения", allow: "Разрешено", networks: "Сети", stats: "Статистика",
    history: "История", settings: "Настройки", about: "О программе", leaks: "Проверка",
    lead_leaks: "Глубокая проверка: каждый сервис по отдельности, IPv6, DNS и программы, которые не смотрят на системный прокси. Занимает несколько секунд.",
    lk_run: "Проверить на утечки", lk_again: "Проверить ещё раз", lk_running: "Проверяю… несколько секунд", lk_at: "Проверено в",
    lk_ok: "Всё чисто", lk_warn: "Есть на что посмотреть", lk_bad: "Найдена утечка",
    lk_v4: "Внешний IP", lk_v4_ok: "Все сервисы видят один адрес, и он разрешён.", lk_v4_split: "Сервисы видят разные адреса - часть трафика идёт мимо VPN.",
    lk_v4_notallowed: "Адрес не разрешён: защищаемые программы будут на паузе.", lk_v4_none: "Ни один сервис не ответил - нет интернета?",
    lk_direct: "Программы без прокси", lk_direct_none: "Системный прокси не задан - все программы идут одним путём.",
    lk_direct_ok: "Через прокси и напрямую - один адрес: VPN заворачивает весь трафик.",
    lk_direct_bad: "Программы, которые не смотрят на системный прокси (терминал, Claude Code, git, многие CLI), выходят с другого адреса. Включите в VPN-клиенте режим TUN («весь трафик»).",
    lk_direct_warn: "Без прокси трафик идёт с другого адреса, но он тоже разрешён.",
    lk_v6: "IPv6", lk_v6_off: "Проверка IPv6 выключена в настройках.", lk_v6_none: "IPv6 нет - утечки через него быть не может.",
    lk_v6_ok: "IPv6 идёт через разрешённый адрес.", lk_v6_bad: "По IPv6 программы выходят мимо VPN. Выключите IPv6 в системе или включите его поддержку в VPN.",
    lk_dns: "DNS", lk_dns_none: "Не удалось определить DNS-сервер.", lk_dns_ok: "DNS-сервер в той же стране, что и IP.",
    lk_dns_warn: "Запросы к сайтам идут через DNS в другой стране - скорее всего, у провайдера. Включите в VPN «DNS через туннель».",
    lk_web: "Браузер", lk_web_d: "Утечку через WebRTC проверяет расширение Zaslon для браузера.",
    lk_services: "Ответы сервисов", lk_noans: "нет ответа",
    lead_overview: "Что сейчас с сетью и защищёнными приложениями",
    lead_apps: "Zaslon замораживает выбранные программы, когда сеть или IP не те. У каждой могут быть свои правила.",
    lead_allow: "Где приложениям можно работать. Подходит хоть что-то одно - значит можно.",
    lead_networks: "В доверенных сетях (дом, офис) приложения работают без проверки IP. Сеть узнаётся по её роутеру.",
    lead_stats: "Сколько раз Zaslon вмешивался за последние 14 дней",
    lead_history: "Последние события",
    lead_settings: "Изменения сохраняются сразу",
    ip: "Внешний IP", ipv6: "IPv6", dns: "DNS", network: "Сеть", none: "нет", offline: "нет интернета", checking: "проверяю…",
    ipv6_none: "IPv6 нет или он выключен", dns_ok: "та же страна, что у IP", dns_leak: "идёт мимо VPN",
    h_ok: "Защита включена", h_frozen: "Приложения заморожены", h_blocked: "Приложения закрыты", h_starting: "Проверяю IP…", close_in: "закрою через",
    no_apps: "Защищаемые приложения не запущены", dns_unknown: "не удалось определить",
    trusted_net: "Доверенная сеть", usual_net: "Обычная сеть", unknown_net: "Роутер не виден",
    trust: "Доверять этой сети", allow_ip: "Разрешить этот IP", allow_country: "Разрешить страну", check: "Проверить",
    pause: "Пауза", pause15: "15 минут", pause60: "1 час", pauseF: "До перезапуска", unpause: "Снять паузу",
    tz: "Часовой пояс выдаёт VPN", tz_d: "сайты видят пояс компьютера, а он не подходит к стране IP. Поменяйте его в Системных настройках → Основные → Дата и время",
    o_tz: "Часовой пояс и страна IP", o_tz_d: "Предупреждать, если пояс компьютера не подходит к стране IP",
    split: "Раздельная маршрутизация", split_d: "сервисы проверки IP видят разные адреса, но claude.ai, chatgpt.com и другие видят VPN, и программы проверяются по ним",
    others: "Другие сервисы видят", running: "запущено", not_running: "не запущено", frozen: "заморожено", blocked: "закрыто", ok: "работает",
    own_rules: "Свои правила", shared_rules: "Общие правила", rule_hint: "Где можно работать именно этому приложению. Пусто - значит общие правила со страницы «Разрешено».",
    remove_rule: "Вернуть общие правила", browsers: "Браузеры", browsers_hint: "Для ИИ в браузере. Браузер замирает целиком, со всеми вкладками, поэтому удобнее открывать ИИ в отдельном браузере и защищать только его.", browsers_safari: " Safari защитить нельзя: его вкладки работают в общих системных процессах macOS.", show_all: "Показать все программы", show_less: "Только программы с этого компьютера", hidden_n: "ещё", hidden_hint: "Скрыты программы, которых нет на этом компьютере и которые здесь ни разу не запускались.",
    cat_ai: "ИИ", cat_work: "Работа", cat_freelance: "Фриланс", cat_crypto: "Криптобиржи и трейдинг", cat_media: "Музыка, видео и игры", cat_chat: "Общение",
    cat_all: "Защищать все", cat_none: "Снять все", cat_sites: "Сайты в расширении",
    cat_hint: "Эти сервисы блокируют аккаунты за IP из неподходящей страны. «Защищать все» включает все программы группы и её сайты в расширении Zaslon.",
    custom: "Свои приложения", add_custom: "Добавить", custom_name: "Название", custom_match: "Имя файла или часть пути, через запятую",
    remove: "Удалить", ips: "IP и подсети", countries: "Страны", add: "Добавить", ip_ph: "64.137.54.87 или 64.137.54.0/24",
    country_ph: "Начните вводить страну", no_ips: "Нет разрешённых IP", no_countries: "Нет разрешённых стран",
    current_net: "Текущая сеть", router: "Роутер", net_name: "Название, например «Дом»", no_trusted: "Доверенных сетей пока нет",
    here: "вы здесь", rename: "Переименовать",
    s_saves: "раз VPN вернулся вовремя", s_freezes: "заморозок", s_blocks: "раз закрыл приложения", s_time: "в заморозке всего",
    legend_saves: "вернулся вовремя", legend_blocks: "закрыто", legend_other: "заморожено", trusted_list: "Доверенные сети", session: "С запуска Zaslon",
    g_protect: "Защита", g_iface: "Интерфейс", g_system: "Система", g_files: "Файлы и помощь",
    o_freeze: "Замораживать при смене сети", o_freeze_d: "Пока Zaslon проверяет IP, обычно доля секунды",
    o_offline: "Замораживать без интернета", o_offline_d: "Когда интернет пропал целиком",
    o_ipv6: "Проверять IPv6", o_ipv6_d: "Ловит VPN, которые заворачивают только IPv4",
    o_dns: "Утечка DNS", o_dns_d: "Запросы к сайтам идут мимо VPN", dns_warn: "Предупреждать", dns_block: "Замораживать", dns_off: "Не проверять",
    o_keep: "Не закрывать программы", o_keep_d: "Ждут замороженными, пока не вернётся разрешённый IP: несохранённое не пропадёт",
    o_polite: "Закрывать вежливо", o_polite_d: "Разморозить, чтобы программа сохранилась и вышла сама. На эти секунды у неё есть сеть с неразрешённым IP",
    close_now: "Закрыть программы сейчас",
    profiles: "Профили", prof_d: "Набор правил под именем: например, «Работа: только NL» и «Личное: NL, DE, FI». Переключаются в один клик здесь и в окне у часов. Правки, сделанные в профиле, остаются в нём",
    prof_ph: "Название профиля", prof_save: "Сохранить текущие правила", prof_save_as: "Сохранить как новый", prof_switch: "Включить", prof_active: "текущий",
    prof_rules: "Правила профиля", prof_nocountries: "стран нет", prof_apprules: "правил программ",
    o_route: "Маршрут до ИИ-сервисов", o_route_d: "Спрашивать claude.ai, chatgpt.com и api.openai.com, какой адрес они видят. Ловит VPN, который пускает их мимо туннеля",
    o_grace: "Ждать разрешённый IP", o_grace_d: "Потом приложения закрываются", o_close: "Ждать закрытия", o_close_d: "Потом закрыть принудительно",
    o_interval: "Сверять IP раз в", o_interval_d: "Когда всё в порядке", o_agree: "Сервисов должны совпасть", o_agree_d: "Чтобы поверить IP",
    o_menubar: "В строке меню", mb_dot: "Точка в строке меню", mb_dot_d: "Зелёная, оранжевая или красная, по состоянию защиты", mb_flag: "Флаг в строке меню", mb_ip: "IP в строке меню", mb_ip_d: "Выключите на созвонах с показом экрана",
    o_theme: "Тема", theme_system: "Как в системе", theme_light: "Светлая", theme_dark: "Тёмная",
    o_lang: "Язык", lang_auto: "Как в системе", o_notify: "Уведомления",
    o_autostart: "Запускать при входе в систему", o_update: "Проверять обновления", o_update_d: "Несколько раз в день, ставятся только по клику", tg_t: "Уведомления в Telegram", tg_d: "Бот Zaslon напишет, когда VPN отвалится и программы встанут на паузу, и когда всё вернётся. Удобно, если Claude Code или другой агент работает без вас. Адреса в сообщения не попадают, только страна.", tg_on: "Подключено. Сообщения приходят в чат с ботом Zaslon.", tg_wait: "Откройте Telegram и нажмите «Старт» в боте Zaslon…", tg_link: "Подключить", tg_again: "Открыть ещё раз", tg_test: "Проверить", tg_off: "Отключить",
    o_ping: "Учитывать меня в счётчике пользователей", o_ping_d: "Раз в день - только версия и система. Без IP и без номера установки", on: "Да", off: "Нет",
    o_backup: "Копия чатов", o_backup_d: "Раз в час сохранять чаты Claude Code, Codex и Claude desktop (Code, Cowork) у вас на диске, сжато. Удалённые чаты в копии остаются", open_backup: "Открыть копии чатов",
    open_config: "Открыть config.yaml", open_log: "Открыть журнал", report: "Сообщить о проблеме", sec: "с",
    update_avail: "Доступна версия", update_btn: "Обновить", saved: "Сохранено", whats_new: "Что нового в", all_changes: "Все версии", about_text: "Kill switch для приложений: замораживает выбранные программы, когда отваливается VPN или меняется IP. Открытый код, ничего не отправляет без вашего согласия.",
    made: "Сделано в Efimov Dev", repo: "Zaslon на GitHub", based_on: "Основан на Kordon 1.2.2 © Efimov Dev", github: "Исходный код Kordon 1.2.2 (GPL-3.0), на котором основан Zaslon", license: "Лицензия GPL-3.0", telegram: "Написать в Telegram",
    history_empty: "Пока ничего не случилось", paused_until: "Пауза до", paused_forever: "Пауза до перезапуска",
  },
  en: {
    overview: "Overview", apps: "Apps", allow: "Allowed", networks: "Networks", stats: "Statistics",
    history: "History", settings: "Settings", about: "About", leaks: "Leak check",
    lead_leaks: "A deep check: every service on its own, IPv6, DNS, and programs that ignore the system proxy. Takes a few seconds.",
    lk_run: "Check for leaks", lk_again: "Check again", lk_running: "Checking… a few seconds", lk_at: "Checked at",
    lk_ok: "All clean", lk_warn: "Worth a look", lk_bad: "A leak found",
    lk_v4: "Public IP", lk_v4_ok: "All services see one address, and it is allowed.", lk_v4_split: "Services see different addresses - some traffic bypasses the VPN.",
    lk_v4_notallowed: "The address isn't allowed: protected apps will be paused.", lk_v4_none: "No service answered - no internet?",
    lk_direct: "Programs without the proxy", lk_direct_none: "No system proxy - all programs take the same way.",
    lk_direct_ok: "With and without the proxy - the same address: the VPN carries all traffic.",
    lk_direct_bad: "Programs that ignore the system proxy (terminal, Claude Code, git, most CLIs) go out from another address. Turn on TUN (\"all traffic\") mode in the VPN client.",
    lk_direct_warn: "Without the proxy traffic leaves from another address, but it is allowed too.",
    lk_v6: "IPv6", lk_v6_off: "IPv6 checking is off in the settings.", lk_v6_none: "No IPv6 - nothing can leak through it.",
    lk_v6_ok: "IPv6 goes through an allowed address.", lk_v6_bad: "Over IPv6 programs bypass the VPN. Turn IPv6 off in the system or enable it in the VPN.",
    lk_dns: "DNS", lk_dns_none: "Couldn't tell the DNS server.", lk_dns_ok: "The DNS server is in the same country as the IP.",
    lk_dns_warn: "Site lookups go through DNS in another country - probably your ISP's. Turn on \"DNS through the tunnel\" in the VPN.",
    lk_web: "Browser", lk_web_d: "The Zaslon browser extension checks for WebRTC leaks.",
    lk_services: "Service answers", lk_noans: "no answer",
    lead_overview: "Your network and protected apps right now",
    lead_apps: "Zaslon freezes the chosen apps when the network or IP isn't right. Each one can have its own rules.",
    lead_allow: "Where apps may run. Matching any one entry is enough.",
    lead_networks: "On trusted networks (home, office) apps run without the IP check. A network is recognised by its router.",
    lead_stats: "How often Zaslon stepped in over the last 14 days",
    lead_history: "Recent events",
    lead_settings: "Changes are saved right away",
    ip: "Public IP", ipv6: "IPv6", dns: "DNS", network: "Network", none: "none", offline: "no internet", checking: "checking…",
    ipv6_none: "No IPv6, or it's off", dns_ok: "same country as the IP", dns_leak: "bypasses the VPN",
    h_ok: "Protection is on", h_frozen: "Apps are frozen", h_blocked: "Apps are closed", h_starting: "Checking IP…", close_in: "closing in",
    no_apps: "No protected apps are running", dns_unknown: "couldn't tell",
    trusted_net: "Trusted network", usual_net: "Regular network", unknown_net: "Router not visible",
    trust: "Trust this network", allow_ip: "Allow this IP", allow_country: "Allow country", check: "Check",
    pause: "Pause", pause15: "15 minutes", pause60: "1 hour", pauseF: "Until restart", unpause: "Resume",
    tz: "The time zone gives the VPN away", tz_d: "sites see the computer's time zone, and it doesn't fit the IP's country. Change it in System Settings → General → Date & Time",
    o_tz: "Time zone vs IP country", o_tz_d: "Warn when the computer's time zone doesn't fit the IP's country",
    split: "Split routing", split_d: "the IP services see different addresses, but claude.ai, chatgpt.com and others see the VPN, and apps are checked by those",
    others: "Other services see", running: "running", not_running: "not running", frozen: "frozen", blocked: "closed", ok: "running",
    own_rules: "Own rules", shared_rules: "Shared rules", rule_hint: "Where this app may run. Empty means the shared rules from the Allowed page.",
    remove_rule: "Use shared rules", browsers: "Browsers", browsers_hint: "For AI on the web. A browser freezes whole, with every tab, so it is easier to use a separate browser for AI and protect only that one.", browsers_safari: " Safari can't be protected: its tabs run in shared macOS system processes.", show_all: "Show all apps", show_less: "Only apps on this computer", hidden_n: "more", hidden_hint: "Hidden: apps that aren't on this computer and were never seen running here.",
    cat_ai: "AI", cat_work: "Work", cat_freelance: "Freelance", cat_crypto: "Crypto and trading", cat_media: "Music, video and games", cat_chat: "Chat",
    cat_all: "Protect all", cat_none: "Remove all", cat_sites: "Sites in the extension",
    cat_hint: "These services lock accounts seen from a disallowed country. \"Protect all\" turns on all of the group's apps and its sites in the Zaslon extension.",
    custom: "Your apps", add_custom: "Add", custom_name: "Name", custom_match: "File name or part of the path, comma-separated",
    remove: "Remove", ips: "IPs and subnets", countries: "Countries", add: "Add", ip_ph: "64.137.54.87 or 64.137.54.0/24",
    country_ph: "Start typing a country", no_ips: "No allowed IPs", no_countries: "No allowed countries",
    current_net: "Current network", router: "Router", net_name: "Name, e.g. \"Home\"", no_trusted: "No trusted networks yet",
    here: "you're here", rename: "Rename",
    s_saves: "times the VPN came back in time", s_freezes: "freezes", s_blocks: "times apps were closed", s_time: "spent frozen",
    legend_saves: "back in time", legend_blocks: "closed", legend_other: "frozen", trusted_list: "Trusted networks", session: "Since Zaslon started",
    g_protect: "Protection", g_iface: "Interface", g_system: "System", g_files: "Files and help",
    o_freeze: "Freeze on network change", o_freeze_d: "While Zaslon checks the IP, usually a split second",
    o_offline: "Freeze when offline", o_offline_d: "When the internet is gone entirely",
    o_ipv6: "Check IPv6", o_ipv6_d: "Catches VPNs that tunnel IPv4 only",
    o_dns: "DNS leaks", o_dns_d: "Lookups bypass the VPN", dns_warn: "Warn", dns_block: "Freeze", dns_off: "Don't check",
    o_keep: "Don't close the apps", o_keep_d: "They wait frozen until an allowed IP is back: nothing unsaved is lost",
    o_polite: "Close politely", o_polite_d: "Un-freeze so the app can save and quit on its own. For those seconds it has network access with a disallowed IP",
    close_now: "Close the apps now",
    profiles: "Profiles", prof_d: "A named set of rules: say, “Work: NL only” and “Personal: NL, DE, FI”. Switch in one click here and in the tray window. Edits made in a profile stay with it",
    prof_ph: "Profile name", prof_save: "Save the current rules", prof_save_as: "Save as new", prof_switch: "Switch", prof_active: "active",
    prof_rules: "Profile rules", prof_nocountries: "no countries", prof_apprules: "app rules",
    o_route: "Route to AI services", o_route_d: "Ask claude.ai, chatgpt.com and api.openai.com which address they see. Catches a VPN that sends them around the tunnel",
    o_grace: "Wait for an allowed IP", o_grace_d: "Then the apps are closed", o_close: "Wait for apps to quit", o_close_d: "Then force them",
    o_interval: "Check the IP every", o_interval_d: "While all is well", o_agree: "Services must agree", o_agree_d: "To trust an IP",
    o_menubar: "In the menu bar", mb_dot: "Dot in the menu bar", mb_dot_d: "Green, orange or red, by protection state", mb_flag: "Flag in the menu bar", mb_ip: "IP in the menu bar", mb_ip_d: "Turn off when sharing your screen",
    o_theme: "Theme", theme_system: "As in the system", theme_light: "Light", theme_dark: "Dark",
    o_lang: "Language", lang_auto: "System", o_notify: "Notifications",
    o_autostart: "Start at login", o_update: "Check for updates", o_update_d: "A few times a day, installed only when you click", tg_t: "Telegram alerts", tg_d: "The Zaslon bot writes when the VPN drops and apps are paused, and when it's back. Handy when Claude Code or another agent works without you. No addresses in the messages, only the country.", tg_on: "Connected. Messages go to your chat with the Zaslon bot.", tg_wait: "Open Telegram and press Start in the Zaslon bot…", tg_link: "Connect", tg_again: "Open again", tg_test: "Test", tg_off: "Disconnect",
    o_ping: "Count me among Zaslon's users", o_ping_d: "Once a day - just the version and the OS. No IP, no install id", on: "Yes", off: "No",
    o_backup: "Chat backup", o_backup_d: "Hourly, keep a compressed copy of Claude Code, Codex and Claude desktop (Code, Cowork) chats on this computer. Deleted chats stay in the copy", open_backup: "Open chat backup",
    open_config: "Open config.yaml", open_log: "Open log", report: "Report a problem", sec: "s",
    update_avail: "Version available:", update_btn: "Update", saved: "Saved", whats_new: "What's new in", all_changes: "All versions", about_text: "A kill switch for apps: freezes the apps you choose when the VPN drops or your IP changes. Open source, sends nothing without your consent.",
    made: "Made by Efimov Dev", repo: "Zaslon on GitHub", based_on: "Based on Kordon 1.2.2 © Efimov Dev", github: "Kordon 1.2.2 source (GPL-3.0) Zaslon is based on", license: "GPL-3.0 license", telegram: "Message on Telegram",
    history_empty: "Nothing has happened yet", paused_until: "Paused until", paused_forever: "Paused until restart",
  },
};

const ICONS = {
  overview: '<path d="M3 12h4l3-8 4 16 3-8h4"/>',
  apps: '<rect x="3" y="3" width="7" height="7" rx="1.5"/><rect x="14" y="3" width="7" height="7" rx="1.5"/><rect x="3" y="14" width="7" height="7" rx="1.5"/><rect x="14" y="14" width="7" height="7" rx="1.5"/>',
  allow: '<path d="M12 3l8 3v6c0 4.5-3.4 8-8 9-4.6-1-8-4.5-8-9V6z"/><path d="M8.5 12l2.5 2.5 4.5-5"/>',
  networks: '<path d="M2 9a15 15 0 0120 0"/><path d="M5.5 12.5a10 10 0 0113 0"/><path d="M9 16a5 5 0 016 0"/><circle cx="12" cy="19.5" r="1"/>',
  stats: '<path d="M4 20V10M10 20V4M16 20v-7M22 20H2"/>',
  history: '<circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/>',
  settings: '<circle cx="12" cy="12" r="3"/><path d="M19.4 15a1.7 1.7 0 00.3 1.8l.1.1a2 2 0 11-2.8 2.8l-.1-.1a1.7 1.7 0 00-1.8-.3 1.7 1.7 0 00-1 1.5V21a2 2 0 11-4 0v-.1a1.7 1.7 0 00-1.1-1.5 1.7 1.7 0 00-1.8.3l-.1.1a2 2 0 11-2.8-2.8l.1-.1a1.7 1.7 0 00.3-1.8 1.7 1.7 0 00-1.5-1H3a2 2 0 110-4h.1a1.7 1.7 0 001.5-1.1 1.7 1.7 0 00-.3-1.8l-.1-.1a2 2 0 112.8-2.8l.1.1a1.7 1.7 0 001.8.3H9a1.7 1.7 0 001-1.5V3a2 2 0 114 0v.1a1.7 1.7 0 001 1.5 1.7 1.7 0 001.8-.3l.1-.1a2 2 0 112.8 2.8l-.1.1a1.7 1.7 0 00-.3 1.8V9a1.7 1.7 0 001.5 1H21a2 2 0 110 4h-.1a1.7 1.7 0 00-1.5 1z"/>',
  about: '<circle cx="12" cy="12" r="9"/><path d="M12 11v6M12 7.5v.5"/>',
  leaks: '<circle cx="11" cy="11" r="6.5"/><path d="M16 16l4.5 4.5"/><path d="M8.5 11l1.8 1.8 3.2-3.6"/>',
  check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>',
  snow: '<path d="M12 2v20M4.9 7l14.2 10M4.9 17L19.1 7"/>',
  stop: '<path d="M6 6l12 12M18 6L6 18"/>',
  pause: '<path d="M9 5v14M15 5v14"/>',
};
const svg = (name) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">${ICONS[name]}</svg>`;
const esc = (s) => String(s ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));

const PAGES = ["overview", "apps", "allow", "networks", "leaks", "stats", "history", "settings", "about"];
let S = null; // last state
let showAll = false;
try { showAll = localStorage.getItem("zaslon.showAllApps") === "1"; } catch (_) {}
let page = (location.hash || "#overview").slice(1);
let countries = [];
let openRule = null; // app id whose rule editor is open
let lastJSON = "";
const t = (k) => (L[S?.lang] || L.ru)[k] || L.en[k] || k;

async function api(op, data = {}) {
  const r = await fetch("/api/do", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify({ op, ...data }) });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) {
    toast(j.error || r.statusText);
    return false;
  }
  await refresh(true);
  return true;
}

let toastTimer;
function toast(msg) {
  const el = document.getElementById("toast");
  el.textContent = msg;
  el.hidden = false;
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => (el.hidden = true), 3500);
}

function country(c) {
  if (!c) return "";
  return S.goos === "windows" ? `${esc(c.name)} (${esc(c.code)})` : `${esc(c.flag)} ${esc(c.name)}`;
}

function fmtDur(sec) {
  sec = Math.round(sec || 0);
  const en = S.lang === "en";
  if (sec < 60) return `${sec} ${t("sec")}`;
  const m = Math.floor(sec / 60), h = Math.floor(m / 60);
  if (!h) return `${m} ${en ? "min" : "мин"}`;
  return `${h} ${en ? "h" : "ч"} ${m % 60} ${en ? "min" : "мин"}`;
}

// ---------- pages ----------

function heroActions() {
  const a = [];
  if (S.paused) return `<button class="btn primary" data-op="unpause">${t("unpause")}</button>`;
  if (S.ip && !S.allowedNow && (S.reason === "ip" || S.reason === "v6")) {
    a.push(`<button class="btn primary" data-op="allow_current_ip">${t("allow_ip")}</button>`);
    if (S.country) a.push(`<button class="btn" data-op="allow_current_country">${t("allow_country")}: ${country(S.country)}</button>`);
  }
  if (S.status === "frozen" && S.reason !== "net" && S.apps.some((x) => x.running && x.status === "frozen"))
    a.push(`<button class="btn danger" data-op="close_now">${t("close_now")}</button>`);
  a.push(`<button class="btn" data-op="check_now">${t("check")}</button>`);
  a.push(`<select class="btn" id="pauseSel"><option value="">${t("pause")}…</option><option value="15">${t("pause15")}</option><option value="60">${t("pause60")}</option><option value="0">${t("pauseF")}</option></select>`);
  return a.join("");
}

function heroTitle() {
  if (S.paused) return S.pausedUntil === "forever" ? t("paused_forever") : `${t("paused_until")} ${esc(S.pausedUntil)}`;
  return t("h_" + S.status);
}

// The reason and countdown, then every running app with its own state:
// apps with their own rules can be fine while the rest are frozen.
function heroSub() {
  const lines = [];
  if (!S.paused && (S.status === "frozen" || S.status === "blocked") && S.reasonText) {
    lines.push(esc(S.reasonText) + (S.status === "frozen" && S.reason !== "net" && !S.settings.keep_frozen ? ` · ${t("close_in")} ${S.graceLeft} ${t("sec")}` : ""));
  }
  const run = S.apps.filter((a) => a.running);
  if (!run.length) lines.push(t("no_apps"));
  else lines.push(run.map((a) => `${esc(a.name)} - ${a.status === "frozen" ? t("frozen") : a.status === "blocked" ? t("blocked") : t("ok")}`).join(" · "));
  return lines.join("<br>");
}

function overview() {
  const icon = { ok: "check", frozen: "snow", starting: "snow", blocked: "stop", paused: "pause" }[S.status];
  const grace = S.settings.grace || 1;
  const bar = S.status === "frozen" && S.reason !== "net" && !S.settings.keep_frozen ? `<div class="bar" style="width:${Math.max(0, (S.graceLeft / grace) * 100)}%"></div>` : "";
  const upd = S.update ? `<div class="banner"><b>${t("update_avail")} ${esc(S.update)}</b><span class="grow"></span><button class="btn primary" data-op="install_update">${t("update_btn")}</button></div>` : "";
  const ipV = S.offline ? t("offline") : S.ip ? esc(S.ip) : t("checking");
  const others = (S.others && S.others.length ? `<div class="s">${t("others")}: ${S.others.map(esc).join(", ")}</div>` : "")
    + (S.splitRouting ? `<div class="s good">${t("split")}: ${t("split_d")}</div>` : "")
    + (S.tzMismatch ? `<div class="s bad">${t("tz")}: ${esc(S.timeZone)} — ${t("tz_d")}</div>` : "");
  const dnsTile = S.dns
    ? `<div class="card tile ${S.dnsLeak ? "warn" : ""}"><div class="k">${t("dns")}</div><div class="v">${esc(S.dns)}</div><div class="s">${country(S.dnsCountry)} · ${S.dnsLeak ? t("dns_leak") : t("dns_ok")}</div></div>`
    : `<div class="card tile"><div class="k">${t("dns")}</div><div class="v">-</div><div class="s">${t("dns_unknown")}</div></div>`;
  const netTile = S.network
    ? `<div class="card tile"><div class="k">${t("network")}</div><div class="v">${esc(S.network)}</div><div class="s">${t("trusted_net")}</div></div>`
    : `<div class="card tile"><div class="k">${t("network")}</div><div class="v">${S.netId ? t("usual_net") : t("unknown_net")}</div>${S.netId ? `<div class="s selectable">${t("router")} ${esc(S.netId)}</div><div class="row"><button class="btn small" data-go="networks">${t("trust")}…</button></div>` : ""}</div>`;
  return `${upd}
  <div class="card hero ${S.status}">
    <div class="orb">${svg(icon)}</div>
    <div class="hero-text"><div class="title">${heroTitle()}</div><div class="sub">${heroSub()}</div></div>
    <div class="actions">${heroActions()}</div>${bar}
  </div>
  <div class="grid">
    <div class="card tile"><div class="k">${t("ip")}</div><div class="v selectable">${ipV}</div><div class="s">${country(S.country)}</div>${others}</div>
    <div class="card tile ${S.reason === "v6" ? "warn" : ""}"><div class="k">${t("ipv6")}</div><div class="v selectable">${S.ip6 ? esc(S.ip6) : "-"}</div><div class="s">${S.ip6 ? country(S.country6) : t("ipv6_none")}</div></div>
    ${dnsTile}
    ${netTile}
  </div>
  <h2>${t("stats")}</h2>
  ${statsNumbers()}`;
}

function ruleEditor(app) {
  const r = app.rule || { ips: [], countries: [] };
  return `<div class="rule">
    <div class="hint">${t("rule_hint")}</div>
    ${allowEditor(r, app.id)}
    ${app.rule ? `<button class="btn small" style="margin-top:12px" data-op="remove_rule" data-app="${esc(app.id)}">${t("remove_rule")}</button>` : ""}
  </div>`;
}

// A steady colour per app name, so the list is easy to scan.
function avatarStyle(name) {
  let h = 0;
  for (const ch of name) h = (h * 31 + ch.charCodeAt(0)) % 360;
  return `background:hsl(${h} 60% 50% / .16);color:hsl(${h} 55% 45%)`;
}

function appRow(a) {
  const st = !a.running ? `<span class="badge">${t("not_running")}</span>`
    : `<span class="badge ${esc(a.status)}">${a.status === "frozen" ? t("frozen") : a.status === "blocked" ? t("blocked") : t("running")}</span>`;
  const rules = a.enabled
    ? `<button class="btn small" data-rule="${esc(a.id)}">${a.rule ? t("own_rules") : t("shared_rules")} ▾</button>` : "";
  const toggle = a.custom
    ? `<button class="btn small danger" data-op="remove_custom" data-app="${esc(a.id)}">${t("remove")}</button>`
    : `<label class="switch"><input type="checkbox" data-toggle="${esc(a.id)}" ${a.enabled ? "checked" : ""}><span></span></label>`;
  const meta = a.custom ? esc((a.match || []).join(", ")) : (a.enabled ? st : "");
  const av = a.icon ? `<img class="avatar icon" src="/api/icon/${encodeURIComponent(a.id)}" alt="">`
    : a.logo ? `<div class="avatar logo" style="background:${esc(a.logo.bg)}"><img src="logos/${esc(a.logo.file)}.svg" alt=""></div>`
    : `<div class="avatar" style="${avatarStyle(a.name)}">${esc(a.name[0])}</div>`;
  return `<div class="item">${av}
    <div><div class="name">${esc(a.name)}</div><div class="meta">${meta}</div></div>
    <div class="end">${a.custom ? st : ""}${rules}${toggle}</div></div>
    ${openRule === a.id && a.enabled ? ruleEditor(a) : ""}`;
}

function apps() {
  const byState = (a, b) => (b.enabled - a.enabled) || a.name.localeCompare(b.name);
  const shown = (a) => showAll || a.custom || a.enabled || a.running || a.here;
  const hidden = S.apps.filter((a) => !shown(a)).length;
  const web = S.apps.filter((a) => a.browser && shown(a)).sort(byState);
  const cus = S.apps.filter((a) => a.custom);
  let hintDone = false;
  const cats = (S.cats || []).map((c) => {
    c.sites = c.sites || [];
    const list = S.apps.filter((a) => a.cat === c.id && shown(a)).sort(byState);
    if (!list.length) return "";
    const all = list.every((a) => a.enabled) && (!c.sites.length || c.sitesOn);
    const btn = `<button class="btn small" data-op="${all ? "group_off" : "group_on"}" data-value="${esc(c.id)}">${t(all ? "cat_none" : "cat_all")}</button>`;
    // The group's sites are the first row of the same card as its apps.
    const sites = c.sites.length ? `
      <div class="item sites"><div class="avatar"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.7 3.8 5.7 3.8 9s-1.3 6.3-3.8 9c-2.5-2.7-3.8-5.7-3.8-9S9.5 5.7 12 3z"/></svg></div>
      <div><div class="name">${t("cat_sites")}</div><div class="meta">${c.sites.map(esc).join(", ")}</div></div>
      <div class="end"><label class="switch"><input type="checkbox" data-sites="${esc(c.id)}" ${c.sitesOn ? "checked" : ""}><span></span></label></div></div>` : "";
    const hint = c.id !== "ai" && !hintDone ? `<p class="hint cathint">${t("cat_hint")}</p>` : "";
    if (c.id !== "ai") hintDone = true;
    return `${hint}<div class="cathead"><h2>${t("cat_" + c.id)}</h2>${c.id === "ai" ? "" : btn}</div>
    <div class="card list">${sites}${list.map(appRow).join("")}</div>`;
  }).join("");
  const more = hidden || showAll ? `<div class="showall"><button class="btn" id="showAll">${showAll ? t("show_less") : `${t("show_all")} · ${t("hidden_n")} ${hidden}`}</button>${showAll ? "" : `<p class="hint">${t("hidden_hint")}</p>`}</div>` : "";
  return `${cats}${more}
  ${web.length ? `<h2>${t("browsers")}</h2>
  <p class="hint">${t("browsers_hint")}${S.goos === "darwin" ? t("browsers_safari") : ""}</p>
  <div class="card list">${web.map(appRow).join("")}</div>` : ""}
  <h2>${t("custom")}</h2>
  <div class="card list">${cus.map(appRow).join("")}
    <div class="item"><div class="add" style="flex:1;margin:0">
      <input id="cName" placeholder="${t("custom_name")}" style="max-width:180px">
      <input id="cMatch" placeholder="${t("custom_match")}">
      <button class="btn" id="cAdd">${t("add_custom")}</button></div></div>
  </div>`;
}

function allowEditor(r, app = "") {
  const ips = r.ips.length ? r.ips.map((ip) => `<span class="chip selectable">${esc(ip)}<button title="${t("remove")}" data-op="remove_ip" data-app="${esc(app)}" data-value="${esc(ip)}">×</button></span>`).join("") : `<div class="empty">${t("no_ips")}</div>`;
  const cs = r.countries.length ? r.countries.map((c) => `<span class="chip">${country(c)}<button title="${t("remove")}" data-op="remove_country" data-app="${esc(app)}" data-value="${esc(c.code)}">×</button></span>`).join("") : `<div class="empty">${t("no_countries")}</div>`;
  const opts = countries.map((c) => `<option value="${esc(c.name)} (${esc(c.code)})">`).join("");
  return `<div class="k" style="margin-top:6px">${t("countries")}</div><div class="chips">${cs}</div>
    <div class="add"><input list="cl-${esc(app)}" data-addc="${esc(app)}" placeholder="${t("country_ph")}"><datalist id="cl-${esc(app)}">${opts}</datalist><button class="btn" data-addcbtn="${esc(app)}">${t("add")}</button></div>
    <div class="k" style="margin-top:14px">${t("ips")}</div><div class="chips">${ips}</div>
    <div class="add"><input data-addip="${esc(app)}" placeholder="${t("ip_ph")}"><button class="btn" data-addipbtn="${esc(app)}">${t("add")}</button></div>`;
}

function allow() {
  return `${profilesCard()}<div class="card pad">${S.activeProfile ? `<div class="k">${t("prof_rules")}: <b>${esc(S.activeProfile)}</b></div>` : ""}${allowEditor(S.allow)}</div>`;
}

function profilesCard() {
  const ps = S.profiles || [];
  const rows = ps.map((p) => {
    const sum = [(p.countries || []).join(", ") || t("prof_nocountries"), p.ips ? `${t("ips")}: ${p.ips}` : "", p.appRules ? `${t("prof_apprules")}: ${p.appRules}` : ""].filter(Boolean).join(" · ");
    return `<div class="item"><div class="avatar">${svg("allow")}</div>
      <div class="txt"><div class="name">${esc(p.name)}${p.active ? ` <span class="tag good">${t("prof_active")}</span>` : ""}</div><div class="sub">${esc(sum)}</div></div>
      ${p.active ? "" : `<button class="btn small primary" data-op="profile_switch" data-value="${esc(p.name)}">${t("prof_switch")}</button>`}
      <button class="btn small danger" data-op="profile_delete" data-value="${esc(p.name)}">${t("remove")}</button></div>`;
  }).join("");
  return `<h2>${t("profiles")}</h2><div class="card pad">
    <div class="sub" style="margin-bottom:10px">${t("prof_d")}</div>
    ${rows ? `<div class="list">${rows}</div>` : ""}
    <div class="add" style="margin-top:10px"><input id="profName" maxlength="40" placeholder="${t("prof_ph")}"><button class="btn" id="profSave">${S.activeProfile ? t("prof_save_as") : t("prof_save")}</button></div></div>`;
}

function networks() {
  const list = (S.trusted || []).map((n) => `<div class="item"><div class="avatar">${svg("networks")}</div>
    <div><div class="name">${esc(n.name)} ${n.current ? `<span class="badge ok">${t("here")}</span>` : ""}</div><div class="meta selectable">${t("router")} ${esc(n.id)}</div></div>
    <div class="end"><button class="btn small" data-rename="${esc(n.id)}" data-name="${esc(n.name)}">${t("rename")}</button><button class="btn small danger" data-op="untrust_network" data-value="${esc(n.id)}">${t("remove")}</button></div></div>`).join("");
  const cur = S.network ? "" : `<h2>${t("current_net")}</h2><div class="card pad">${S.netId
    ? `<div class="meta selectable">${t("router")} ${esc(S.netId)}</div><div class="add"><input id="netName" placeholder="${t("net_name")}"><button class="btn primary" id="trustBtn">${t("trust")}</button></div>`
    : `<div class="empty">${t("unknown_net")}</div>`}</div>`;
  return `${cur}<h2>${t("trusted_list")}</h2><div class="card list">${list || `<div class="item"><div class="empty">${t("no_trusted")}</div></div>`}</div>`;
}

function statsNumbers() {
  const tot = S.stats.days.reduce((a, d) => ({ saves: a.saves + d.saves, freezes: a.freezes + d.freezes, blocks: a.blocks + d.blocks, sec: a.sec + d.frozen_seconds }), { saves: 0, freezes: 0, blocks: 0, sec: 0 });
  return `<div class="stats">
    <div class="card stat"><div class="n">${tot.saves}</div><div class="l">${t("s_saves")}</div></div>
    <div class="card stat"><div class="n">${tot.freezes}</div><div class="l">${t("s_freezes")}</div></div>
    <div class="card stat"><div class="n">${tot.blocks}</div><div class="l">${t("s_blocks")}</div></div>
    <div class="card stat"><div class="n">${fmtDur(tot.sec)}</div><div class="l">${t("s_time")}</div></div>
  </div>`;
}

function chart() {
  const days = S.stats.days;
  const max = Math.max(1, ...days.map((d) => d.saves + d.blocks + Math.max(0, d.freezes - d.saves - d.blocks)));
  const W = 700, H = 150, bw = W / days.length;
  const bars = days.map((d, i) => {
    const x = i * bw + bw * 0.2, w = bw * 0.6;
    const other = Math.max(0, d.freezes - d.saves - d.blocks);
    const hs = (d.saves / max) * (H - 24), hb = (d.blocks / max) * (H - 24), ho = (other / max) * (H - 24);
    let y = H - 20;
    const seg = (h, c) => { if (h <= 0) return ""; y -= h; return `<rect x="${x}" y="${y}" width="${w}" height="${h}" rx="3" fill="${c}"/>`; };
    const label = d.date.slice(8) + "." + d.date.slice(5, 7);
    return seg(hs, "var(--ok)") + seg(hb, "var(--bad)") + seg(ho, "var(--warn)") +
      `<text x="${x + w / 2}" y="${H - 4}" text-anchor="middle" font-size="10" fill="var(--muted)">${label}</text>`;
  }).join("");
  return `<div class="card chart"><svg viewBox="0 0 ${W} ${H}" preserveAspectRatio="none">${bars}<line x1="0" x2="${W}" y1="${H - 20}" y2="${H - 20}" stroke="var(--line)"/></svg>
    <div class="legend"><span><i style="background:var(--ok)"></i>${t("legend_saves")}</span><span><i style="background:var(--bad)"></i>${t("legend_blocks")}</span><span><i style="background:var(--warn)"></i>${t("legend_other")}</span></div></div>`;
}

function stats() {
  const s = S.stats.session;
  return `${statsNumbers()}<h2>14 ${S.lang === "en" ? "days" : "дней"}</h2>${chart()}
    <h2>${t("session")}</h2><div class="card pad">${t("s_freezes")}: <b>${s.Freezes}</b> · ${t("legend_saves")}: <b>${s.Saves}</b> · ${t("legend_blocks")}: <b>${s.Blocks}</b> · ${t("s_time")}: <b>${fmtDur(s.FrozenSeconds)}</b></div>`;
}

function history() {
  if (!S.history || !S.history.length) return `<div class="card pad empty">${t("history_empty")}</div>`;
  return `<div class="card list hist">${S.history.map((h) => `<div class="item"><span class="dot ${esc(h.kind)}"></span><span class="time">${esc(h.date)} ${esc(h.time)}</span><span class="selectable">${esc(h.text)}</span></div>`).join("")}</div>`;
}

function toggleSet(key, title, desc, value) {
  return `<div class="set"><div class="txt"><b>${title}</b>${desc ? `<span>${desc}</span>` : ""}</div><label class="switch"><input type="checkbox" data-set="${key}" ${value ? "checked" : ""}><span></span></label></div>`;
}
function numSet(key, title, desc, value, unit = t("sec")) {
  return `<div class="set"><div class="txt"><b>${title}</b><span>${desc}</span></div><div class="field"><input type="number" min="0" data-num="${key}" value="${value}"> ${unit}</div></div>`;
}
function selSet(key, title, desc, value, opts) {
  return `<div class="set"><div class="txt"><b>${title}</b>${desc ? `<span>${desc}</span>` : ""}</div><div class="field"><select data-sel="${key}">${opts.map(([v, l]) => `<option value="${v}" ${v === value ? "selected" : ""}>${l}</option>`).join("")}</select></div></div>`;
}

function settings() {
  const s = S.settings;
  return `<h2>${t("g_protect")}</h2><div class="card">
    ${toggleSet("freeze_on_network_change", t("o_freeze"), t("o_freeze_d"), s.freeze_on_network_change)}
    ${toggleSet("block_when_offline", t("o_offline"), t("o_offline_d"), s.block_when_offline)}
    ${toggleSet("check_ipv6", t("o_ipv6"), t("o_ipv6_d"), s.check_ipv6)}
    ${toggleSet("route_check", t("o_route"), t("o_route_d"), s.route_check)}
    ${selSet("timezone_check", t("o_tz"), t("o_tz_d"), s.timezone_check, [["warn", t("on")], ["off", t("off")]])}
    ${selSet("dns_check", t("o_dns"), t("o_dns_d"), s.dns_check, [["warn", t("dns_warn")], ["block", t("dns_block")], ["off", t("dns_off")]])}
    ${toggleSet("keep_frozen", t("o_keep"), t("o_keep_d"), s.keep_frozen)}
    ${s.keep_frozen ? "" : numSet("grace", t("o_grace"), t("o_grace_d"), s.grace)}
    ${s.keep_frozen ? "" : toggleSet("close_politely", t("o_polite"), t("o_polite_d"), s.close_politely)}
    ${s.keep_frozen || !s.close_politely ? "" : numSet("close_timeout", t("o_close"), t("o_close_d"), s.close_timeout)}
    ${numSet("check_interval", t("o_interval"), t("o_interval_d"), s.check_interval)}
    ${numSet("min_agree", t("o_agree"), t("o_agree_d"), s.min_agree, "")}
  </div>
  <h2>${t("g_iface")}</h2><div class="card">
    ${toggleSet("menubar_dot", t("mb_dot"), t("mb_dot_d"), s.menubar_dot)}
    ${toggleSet("menubar_flag", t("mb_flag"), "", s.menubar_flag)}
    ${toggleSet("menubar_ip", t("mb_ip"), t("mb_ip_d"), s.menubar_ip)}
    ${selSet("theme", t("o_theme"), "", s.theme || "system", [["system", t("theme_system")], ["light", t("theme_light")], ["dark", t("theme_dark")]])}
    ${selSet("language", t("o_lang"), "", s.language, [["auto", t("lang_auto")], ["ru", "Русский"], ["en", "English"]])}
    ${toggleSet("notifications", t("o_notify"), "", s.notifications)}
  </div>
  <h2>${t("g_system")}</h2><div class="card">
    <div class="set"><div class="txt"><b>${t("o_autostart")}</b></div><label class="switch"><input type="checkbox" id="autostart" ${S.autostart ? "checked" : ""}><span></span></label></div>
    ${toggleSet("chat_backup", t("o_backup"), t("o_backup_d"), s.chat_backup)}
    ${S.updates ? toggleSet("update_check", t("o_update"), t("o_update_d"), s.update_check) : ""}
    ${!S.cloud ? "" : selSet("usage_ping", t("o_ping"), t("o_ping_d"), s.usage_ping === "on" ? "on" : "off", [["on", t("on")], ["off", t("off")]])}
  </div>
  ${!S.cloud ? "" : `<h2>Telegram</h2><div class="card">
    <div class="set"><div class="txt"><b>${t("tg_t")}</b><span>${S.telegram?.linked ? t("tg_on") : S.telegram?.waiting ? t("tg_wait") : t("tg_d")}</span></div>
      <div class="field" style="gap:8px;display:flex">${S.telegram?.linked
        ? `<button class="btn small" data-op="tg_test">${t("tg_test")}</button><button class="btn small danger" data-op="tg_unlink">${t("tg_off")}</button>`
        : `<button class="btn small primary" data-op="tg_link">${S.telegram?.waiting ? t("tg_again") : t("tg_link")}</button>`}</div></div>
  </div>`}
  <h2>${t("g_files")}</h2><div class="card pad" style="display:flex;gap:8px;flex-wrap:wrap">
    <button class="btn" data-op="open_config">${t("open_config")}</button>
    <button class="btn" data-op="open_log">${t("open_log")}</button>
    <button class="btn" data-op="open_backup">${t("open_backup")}</button>
    <button class="btn" data-op="report">${t("report")}</button>
  </div>`;
}

function about() {
  return `<div class="card about"><img src="icon.png" alt=""><div class="big">Zaslon ${esc(S.version)}</div>
    <p>${t("about_text")}</p>
    <div class="links"><button class="btn" data-url="https://github.com/electronduke5/zaslon">${t("repo")}</button><button class="btn" data-url="https://github.com/ef1m03/kordon/tree/e01c7c43">${t("github")}</button></div>
    <p style="font-size:12px">${t("license")}. ${t("based_on")}</p></div>
  ${S.notes && S.notes.length ? `<h2>${t("whats_new")} ${esc(S.version)}</h2>
  <div class="card notes"><ul>${S.notes.map((n) => `<li><b>${esc(n.title)}</b>${n.text ? ` - ${esc(n.text)}` : ""}</li>`).join("")}</ul></div>` : ""}`;
}

// ---------- leak check ----------

function ccName(code) {
  const c = countries.find((x) => x.code === code);
  return code ? (c ? country(c) : esc(code)) : "?";
}

// Each finding: a level (ok, warn, bad, info), a title and a line of explanation.
function leakFindings(r) {
  const out = [];
  const v4 = r.v4.filter((a) => !a.error), ips = [...new Set(v4.map((a) => a.ip))];
  const addr = (a) => `<b class="selectable">${esc(a.ip)}</b> · ${ccName(a.country)}`;
  if (!v4.length) out.push(["warn", t("lk_v4"), t("lk_v4_none")]);
  else if (ips.length > 1) out.push(["bad", t("lk_v4"), `${t("lk_v4_split")} ${ips.map((ip) => addr(v4.find((a) => a.ip === ip))).join(", ")}`]);
  else if (!v4[0].allowed) out.push(["warn", t("lk_v4"), `${addr(v4[0])}. ${t("lk_v4_notallowed")}`]);
  else out.push(["ok", t("lk_v4"), `${addr(v4[0])}. ${t("lk_v4_ok")}`]);

  if (!r.proxy) out.push(["info", t("lk_direct"), t("lk_direct_none")]);
  else {
    const d = r.direct.find((a) => !a.error);
    if (!d || ips.includes(d.ip)) out.push(["ok", t("lk_direct"), `${t("lk_direct_ok")} <span class="muted">(${esc(r.proxy)})</span>`]);
    else if (!d.allowed) out.push(["bad", t("lk_direct"), `${addr(d)}. ${t("lk_direct_bad")}`]);
    else out.push(["warn", t("lk_direct"), `${addr(d)}. ${t("lk_direct_warn")}`]);
  }

  if (r.v6off) out.push(["info", t("lk_v6"), t("lk_v6_off")]);
  else {
    const v6 = r.v6.filter((a) => !a.error);
    if (!v6.length) out.push(["ok", t("lk_v6"), t("lk_v6_none")]);
    else if (v6.some((a) => !a.allowed)) out.push(["bad", t("lk_v6"), `${addr(v6.find((a) => !a.allowed))}. ${t("lk_v6_bad")}`]);
    else out.push(["ok", t("lk_v6"), `${addr(v6[0])}. ${t("lk_v6_ok")}`]);
  }

  if (!r.dns) out.push(["info", t("lk_dns"), t("lk_dns_none")]);
  else if (v4.length && r.dns.country && v4[0].country && r.dns.country !== v4[0].country) out.push(["warn", t("lk_dns"), `${addr(r.dns)}. ${t("lk_dns_warn")}`]);
  else out.push(["ok", t("lk_dns"), `${addr(r.dns)}. ${t("lk_dns_ok")}`]);

  out.push(["info", t("lk_web"), t("lk_web_d")]);
  return out;
}

function leaks() {
  const L = S.leaks || {};
  const btn = `<button class="btn primary" data-op="check_leaks" ${L.running ? "disabled" : ""}>${L.running ? t("lk_running") : L.report ? t("lk_again") : t("lk_run")}</button>`;
  if (!L.report) return `<div class="card pad leak-start">${btn}</div>`;
  const f = leakFindings(L.report);
  const worst = f.some((x) => x[0] === "bad") ? "bad" : f.some((x) => x[0] === "warn") ? "warn" : "ok";
  const at = new Date(L.report.at).toLocaleTimeString(S.lang === "en" ? "en-GB" : "ru-RU", { hour: "2-digit", minute: "2-digit", second: "2-digit" });
  const icon = { ok: "check", warn: "snow", bad: "stop", info: "about" };
  const rows = (list) => list.map((a) => `<tr><td class="muted">${esc(a.service.replace(/^https?:\/\//, ""))}</td><td class="selectable">${a.error ? `<span class="muted">${t("lk_noans")}</span>` : esc(a.ip)}</td><td>${a.error ? "" : ccName(a.country)}</td></tr>`).join("");
  return `<div class="card leak-sum ${worst}"><div class="orb">${svg(icon[worst])}</div>
      <div><div class="title">${t("lk_" + worst)}</div><div class="sub">${t("lk_at")} ${esc(at)}</div></div><span class="grow"></span>${btn}</div>
    <div class="card list">${f.map(([lv, title, text]) => `<div class="item leak ${lv}"><span class="lv">${svg(icon[lv])}</span><div><div class="name">${title}</div><div class="meta">${text}</div></div></div>`).join("")}</div>
    <h2>${t("lk_services")}</h2>
    <div class="card pad"><table class="lk-table">${rows(L.report.v4)}${rows(L.report.direct || [])}${rows(L.report.v6 || [])}</table></div>`;
}

const RENDER = { overview, apps, allow, networks, leaks, stats, history, settings, about };

function nav() {
  const bad = S.status === "frozen" || S.status === "blocked";
  document.getElementById("nav").innerHTML = PAGES.map((p) =>
    `<a href="#${p}" class="${p === page ? "on" : ""}">${svg(p)}<span>${t(p)}</span>${p === "overview" && bad ? `<span class="badge ${S.status}">!</span>` : ""}</a>`).join("");
  document.getElementById("ver").textContent = S.version;
  document.getElementById("studio").hidden = !S.studioUrl;
}

function render() {
  if (!PAGES.includes(page)) page = "overview";
  document.documentElement.lang = S.lang;
  const th = S.settings?.theme;
  if (th === "light" || th === "dark") document.documentElement.dataset.theme = th;
  else delete document.documentElement.dataset.theme;
  nav();
  const main = document.getElementById("main");
  const keep = main.scrollTop;
  main.innerHTML = `<div class="page"><h1>${t(page)}</h1><p class="lead">${t("lead_" + page) === "lead_" + page ? "" : t("lead_" + page)}</p>${RENDER[page]()}</div>`;
  main.scrollTop = keep;
}

// Re-render on changes, but never under the user's fingers.
async function refresh(force = false) {
  try {
    const r = await fetch("/api/state");
    if (!r.ok) return;
    const txt = await r.text();
    if (!force && txt === lastJSON) return;
    lastJSON = txt;
    S = JSON.parse(txt);
    const a = document.activeElement;
    if (!force && a && a.closest("main") && (a.tagName === "INPUT" || a.tagName === "SELECT")) return;
    render();
  } catch (_) { /* Zaslon restarting: try again on the next tick */ }
}

// ---------- events ----------

function countryCode(v) {
  const m = /\(([A-Za-z]{2})\)\s*$/.exec(v.trim());
  if (m) return m[1].toUpperCase();
  const byName = countries.find((c) => c.name.toLowerCase() === v.trim().toLowerCase());
  return byName ? byName.code : v.trim().toUpperCase();
}

document.addEventListener("click", async (e) => {
  const el = e.target.closest("[data-op],[data-url],[data-go],[data-rule],[data-addcbtn],[data-addipbtn],[data-rename],#cAdd,#trustBtn,#profSave,#showAll");
  if (!el) return;
  e.preventDefault();
  if (el.dataset.url) return api("open_url", { value: el.dataset.url });
  if (el.dataset.go) { location.hash = el.dataset.go; return; }
  if (el.id === "showAll") {
    showAll = !showAll;
    try { localStorage.setItem("zaslon.showAllApps", showAll ? "1" : "0"); } catch (_) {}
    render();
    return;
  }
  if (el.dataset.rule !== undefined) { openRule = openRule === el.dataset.rule ? null : el.dataset.rule; return render(); }
  if (el.dataset.addcbtn !== undefined) {
    const app = el.dataset.addcbtn, inp = document.querySelector(`[data-addc="${CSS.escape(app)}"]`);
    if (!inp.value.trim()) return;
    if (app && !S.apps.find((a) => a.id === app).rule) await api("set_rule", { app, countries: [countryCode(inp.value)] });
    else await api("add_country", { app, value: countryCode(inp.value) });
    return;
  }
  if (el.dataset.addipbtn !== undefined) {
    const app = el.dataset.addipbtn, inp = document.querySelector(`[data-addip="${CSS.escape(app)}"]`);
    if (!inp.value.trim()) return;
    if (app && !S.apps.find((a) => a.id === app).rule) await api("set_rule", { app, ips: [inp.value.trim()] });
    else await api("add_ip", { app, value: inp.value.trim() });
    return;
  }
  if (el.dataset.rename) {
    // Inline rename (WebKit windows have no prompt()).
    const row = el.closest(".item"), nameEl = row.querySelector(".name");
    nameEl.innerHTML = `<input class="rn" value="${esc(el.dataset.name)}" style="border:1px solid var(--line);border-radius:8px;padding:4px 8px">`;
    const inp = nameEl.querySelector("input");
    inp.focus();
    inp.select();
    const done = async () => { inp.onblur = null; if (inp.value.trim()) await api("rename_network", { app: el.dataset.rename, value: inp.value }); else render(); };
    inp.onblur = done;
    inp.onkeydown = (k) => { if (k.key === "Enter") inp.blur(); if (k.key === "Escape") { inp.onblur = null; render(); } };
    return;
  }
  if (el.id === "cAdd") {
    const name = document.getElementById("cName").value, match = document.getElementById("cMatch").value.split(",");
    if (await api("add_custom", { value: name, ips: match })) toast(t("saved"));
    return;
  }
  if (el.id === "trustBtn") return api("trust_network", { value: document.getElementById("netName").value });
  if (el.id === "profSave") {
    const v = document.getElementById("profName").value.trim();
    if (v && await api("profile_save", { value: v })) toast(t("saved"));
    return;
  }
  const d = el.dataset;
  if (d.op === "remove_rule" && openRule === d.app) openRule = null;
  await api(d.op, { app: d.app || "", value: d.value || "" });
});

document.addEventListener("change", async (e) => {
  const el = e.target;
  if (el.id === "pauseSel" && el.value !== "") return api("pause", { minutes: +el.value });
  if (el.dataset.toggle) return api("toggle_app", { app: el.dataset.toggle });
  if (el.dataset.sites) return api("group_sites", { value: el.dataset.sites });
  if (el.id === "autostart") return api("autostart", { value: el.checked ? "on" : "off" });
  const set = (k, v) => api("settings", { settings: { [k]: v } }).then((ok) => ok && toast(t("saved")));
  if (el.dataset.set) return set(el.dataset.set, el.checked);
  if (el.dataset.num) return set(el.dataset.num, +el.value);
  if (el.dataset.sel) return set(el.dataset.sel, el.value);
});

document.addEventListener("keydown", (e) => {
  if (e.key !== "Enter") return;
  const el = e.target;
  const btn = el.dataset.addc !== undefined ? document.querySelector(`[data-addcbtn="${CSS.escape(el.dataset.addc)}"]`)
    : el.dataset.addip !== undefined ? document.querySelector(`[data-addipbtn="${CSS.escape(el.dataset.addip)}"]`)
    : el.id === "netName" ? document.getElementById("trustBtn") : el.id === "cMatch" ? document.getElementById("cAdd")
    : el.id === "profName" ? document.getElementById("profSave") : null;
  if (btn) btn.click();
});

window.addEventListener("hashchange", () => { page = location.hash.slice(1); openRule = null; render(); });

(async () => {
  await refresh(true);
  countries = await fetch("/api/countries").then((r) => r.json()).catch(() => []);
  if (page === "allow" || page === "apps") render();
  setInterval(refresh, 1000);
})();
