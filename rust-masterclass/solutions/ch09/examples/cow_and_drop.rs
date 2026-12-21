use std::borrow::Cow;

fn ascii_lowercase_if_needed(label: &str) -> Cow<'_, str> {
    if label.bytes().all(|byte| !byte.is_ascii_uppercase()) {
        Cow::Borrowed(label)
    } else {
        Cow::Owned(label.to_ascii_lowercase())
    }
}

struct Reservation {
    name: &'static str,
}

impl Drop for Reservation {
    fn drop(&mut self) {
        println!("released={}", self.name);
    }
}

fn main() {
    let unchanged = ascii_lowercase_if_needed("invoice");
    let changed = ascii_lowercase_if_needed("INVOICE");
    println!(
        "unchanged={} borrowed={}",
        unchanged,
        matches!(&unchanged, Cow::Borrowed(_))
    );
    println!(
        "changed={} borrowed={}",
        changed,
        matches!(&changed, Cow::Borrowed(_))
    );
    {
        let _reservation = Reservation {
            name: "daily-report",
        };
        println!("reserved=daily-report");
    }
}
