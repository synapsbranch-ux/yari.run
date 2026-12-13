//! yari.run desktop shell.
//!
//! Scope is deliberately tiny: window, system tray and native notifications.
//! No business logic, no credentials and no provider calls live in Rust. Everything
//! the user sees comes from the shared web UI in `apps/client`, which reads the API and
//! reports the tray counts through the `set_tray_counts` command. Rust never calls the API.

use tauri::{
    menu::{MenuBuilder, MenuItem, MenuItemBuilder},
    tray::{MouseButton, MouseButtonState, TrayIconBuilder, TrayIconEvent},
    AppHandle, Manager, State, Wry,
};

/// Tray items whose labels follow the counts reported by the web UI.
struct TrayCounters {
    approvals: MenuItem<Wry>,
    agents: MenuItem<Wry>,
}

fn approvals_label(n: Option<u32>) -> String {
    match n {
        Some(n) => format!("Pending approvals: {n}"),
        None => "Pending approvals".to_string(),
    }
}

fn agents_label(n: Option<u32>) -> String {
    match n {
        Some(n) => format!("Agent sessions running: {n}"),
        None => "Agent sessions".to_string(),
    }
}

/// Called by the web UI each time it has fresh counts from the API.
#[tauri::command]
fn set_tray_counts(
    counters: State<'_, TrayCounters>,
    approvals: u32,
    agents: u32,
) -> Result<(), String> {
    counters
        .approvals
        .set_text(approvals_label(Some(approvals)))
        .map_err(|e| e.to_string())?;
    counters
        .agents
        .set_text(agents_label(Some(agents)))
        .map_err(|e| e.to_string())?;
    Ok(())
}

const MENU_OPEN: &str = "open";
const MENU_APPROVALS: &str = "approvals";
const MENU_AGENTS: &str = "agents";
const MENU_QUIT: &str = "quit";

/// Client routes opened by the tray menu.
const ROUTE_HOME: &str = "/";
const ROUTE_APPROVALS: &str = "/approvals";
const ROUTE_AGENTS: &str = "/m/agent";

/// Shows, un-minimizes and focuses the main window.
fn show_main_window(app: &AppHandle) {
    if let Some(window) = app.get_webview_window("main") {
        let _ = window.show();
        let _ = window.unminimize();
        let _ = window.set_focus();
    }
}

/// Navigates the SPA to `route` and brings the window forward.
///
/// The script first dispatches a cancelable `yari:navigate` event so the client can route
/// in-app (keeping in-memory state). If nothing calls `preventDefault()`, it falls back to a
/// plain page load of the route, which the static build serves through its SPA fallback.
fn open_route(app: &AppHandle, route: &str) {
    show_main_window(app);
    if let Some(window) = app.get_webview_window("main") {
        // `route` is one of the compile-time constants above, so interpolating is safe.
        let script = format!(
            "(function(p){{var e=new CustomEvent('yari:navigate',{{detail:{{path:p}},cancelable:true}});\
             if(window.dispatchEvent(e)){{window.location.assign(p);}}}})('{route}')"
        );
        let _ = window.eval(&script);
    }
}

fn build_tray(app: &AppHandle) -> tauri::Result<()> {
    let open = MenuItemBuilder::with_id(MENU_OPEN, "Open yari.run").build(app)?;
    // No number until the web UI has read the real counts from the API.
    let approvals = MenuItemBuilder::with_id(MENU_APPROVALS, approvals_label(None)).build(app)?;
    let agents = MenuItemBuilder::with_id(MENU_AGENTS, agents_label(None)).build(app)?;
    let quit = MenuItemBuilder::with_id(MENU_QUIT, "Quit").build(app)?;

    let menu = MenuBuilder::new(app)
        .item(&open)
        .separator()
        .item(&approvals)
        .item(&agents)
        .separator()
        .item(&quit)
        .build()?;

    let mut tray = TrayIconBuilder::with_id("main")
        .tooltip("yari.run")
        .menu(&menu)
        // Left click shows the window, right click opens the menu.
        .show_menu_on_left_click(false)
        .on_menu_event(|app, event| match event.id().as_ref() {
            MENU_OPEN => open_route(app, ROUTE_HOME),
            MENU_APPROVALS => open_route(app, ROUTE_APPROVALS),
            MENU_AGENTS => open_route(app, ROUTE_AGENTS),
            MENU_QUIT => app.exit(0),
            _ => {}
        })
        .on_tray_icon_event(|tray, event| {
            if let TrayIconEvent::Click {
                button: MouseButton::Left,
                button_state: MouseButtonState::Up,
                ..
            } = event
            {
                show_main_window(tray.app_handle());
            }
        });

    if let Some(icon) = app.default_window_icon() {
        tray = tray.icon(icon.clone());
    }
    tray.build(app)?;
    app.manage(TrayCounters { approvals, agents });
    Ok(())
}

#[cfg_attr(mobile, tauri::mobile_entry_point)]
pub fn run() {
    tauri::Builder::default()
        .plugin(tauri_plugin_notification::init())
        .invoke_handler(tauri::generate_handler![set_tray_counts])
        .setup(|app| {
            build_tray(app.handle())?;
            Ok(())
        })
        .run(tauri::generate_context!())
        .expect("error while running yari.run desktop");
}
