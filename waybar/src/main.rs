use serde::Deserialize;
use std::io::{BufRead, BufReader, Read, Write};
use std::os::unix::net::UnixStream;

const DAEMON_SOCKET: &str = "/tmp/waybar-damon";
const DAEMON_KEY: &str = "netstatus";

const EVERYTHING_ONLINE_SYMBOL: &'static str = "🌊";
const SOMETHING_OFFLINE_SYMBOL: &'static str = "🔥";

#[derive(Deserialize)]
struct Monitor {
    name: String,
    status: i32,
}

#[derive(Deserialize)]
struct StatusResponse {
    generated_at: String,
    monitors: Vec<Monitor>,
}

#[derive(serde::Serialize)]
struct Output {
    text: &'static str,
    tooltip: String,
    class: &'static str,
}

fn request_key() -> Result<String, String> {
    let mut conn =
        UnixStream::connect(DAEMON_SOCKET).map_err(|e| format!("connect to daemon: {e}"))?;
    conn.write_all(format!("{DAEMON_KEY}\n").as_bytes())
        .map_err(|e| format!("write request: {e}"))?;

    let mut reader = BufReader::new(&mut conn);
    let mut line = String::new();
    reader
        .read_line(&mut line)
        .map_err(|e| format!("read status: {e}"))?;
    if !line.starts_with("OK") {
        return Err(format!("daemon: {}", line.trim()));
    }
    let mut body = String::new();
    reader
        .read_to_string(&mut body)
        .map_err(|e| format!("read body: {e}"))?;
    Ok(body)
}

fn fetch_status() -> Result<StatusResponse, String> {
    let body = request_key()?;
    serde_json::from_str(&body).map_err(|e| format!("parse status: {e}"))
}

fn process_monitors(snap: &StatusResponse) -> Vec<String> {
    let down: Vec<String> = snap
        .monitors
        .iter()
        .filter(|m| m.status == 0)
        .map(|m| m.name.clone())
        .collect();
    return down;
}

fn render_down(snap: &StatusResponse, down_monitors: Vec<String>) -> Output {
    Output {
        text: SOMETHING_OFFLINE_SYMBOL,
        class: "down",
        tooltip: format!(
            "{} of {} services down\n\n{}",
            down_monitors.len(),
            snap.monitors.len(),
            down_monitors.join("\n")
        ),
    }
}

fn parse_time(snap: &StatusResponse) -> String {
    const TIMESTAMP_FORMAT: &'static str = "%Y-%m-%d %H:%M:%S";
    let rfc_timestamp = chrono::DateTime::parse_from_rfc3339(&snap.generated_at);
    rfc_timestamp
        .map(|dt| dt.with_timezone(&chrono::Local))
        .map(|dt| dt.format(TIMESTAMP_FORMAT).to_string())
        .unwrap_or_else(|_| snap.generated_at.clone())
}

fn render_up(snap: &StatusResponse) -> Output {
    Output {
        text: EVERYTHING_ONLINE_SYMBOL,
        class: "up",
        tooltip: format!(
            "All {} services online\nLast polled {}",
            snap.monitors.len(),
            parse_time(snap)
        ),
    }
}

fn render(snap: &StatusResponse) -> Output {
    let down_monitors = process_monitors(snap);
    if !down_monitors.is_empty() {
        render_down(snap, down_monitors)
    } else {
        render_up(snap)
    }
}

fn handle_socket_error(e: String) {
    let out = Output {
        text: "FATAL ERROR PARSING RESPONSE FROM UNIX SOCKET",
        class: "unhealthy",
        tooltip: e,
    };
    println!("{}", serde_json::to_string(&out).unwrap());
    std::process::exit(1);
}

fn main() {
    match fetch_status() {
        Ok(s) => println!("{}", serde_json::to_string(&render(&s)).unwrap()),
        Err(e) => handle_socket_error(e),
    }
}
