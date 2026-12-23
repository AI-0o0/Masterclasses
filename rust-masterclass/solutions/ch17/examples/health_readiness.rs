#[derive(Clone, Copy)]
struct Dependencies {
    database: bool,
    broker: bool,
}
fn live() -> u16 {
    200
}
fn ready(deps: Dependencies) -> u16 {
    if deps.database && deps.broker {
        200
    } else {
        503
    }
}
fn main() {
    println!(
        "health={} ready_up={} ready_db_down={}",
        live(),
        ready(Dependencies {
            database: true,
            broker: true
        }),
        ready(Dependencies {
            database: false,
            broker: true
        })
    );
}
