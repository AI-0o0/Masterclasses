use std::cell::{Cell, RefCell};

struct Cache {
    hits: Cell<u32>,
    keys: RefCell<Vec<&'static str>>,
}

fn main() {
    let cache = Cache {
        hits: Cell::new(0),
        keys: RefCell::new(Vec::new()),
    };
    cache.hits.set(cache.hits.get() + 1);
    cache.keys.borrow_mut().push("account:17");
    println!("hits={} keys={:?}", cache.hits.get(), cache.keys.borrow());
}
