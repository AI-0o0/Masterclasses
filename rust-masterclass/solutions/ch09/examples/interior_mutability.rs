use std::cell::{Cell, RefCell};

struct ReportCache {
    hits: Cell<u32>,
    recent_ids: RefCell<Vec<String>>,
}

fn main() {
    let cache = ReportCache {
        hits: Cell::new(0),
        recent_ids: RefCell::new(Vec::new()),
    };
    cache.hits.set(cache.hits.get() + 1);
    cache.hits.set(cache.hits.get() + 1);
    cache
        .recent_ids
        .borrow_mut()
        .push(String::from("report-17"));
    println!(
        "hits={} recent={:?}",
        cache.hits.get(),
        cache.recent_ids.borrow()
    );
}
