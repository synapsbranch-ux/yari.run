fn main() {
    // App commands are listed so that each one gets an explicit `allow-<command>` permission,
    // granted only to the main window in capabilities/default.json.
    tauri_build::try_build(
        tauri_build::Attributes::new()
            .app_manifest(tauri_build::AppManifest::new().commands(&["set_tray_counts"])),
    )
    .expect("failed to run tauri-build");
}
