struct Sequence {
    next: u8,
    end: u8,
}

impl Iterator for Sequence {
    type Item = u8;

    fn next(&mut self) -> Option<Self::Item> {
        if self.next >= self.end {
            return None;
        }
        let current = self.next;
        self.next += 1;
        Some(current)
    }
}

struct SettlementBatch {
    ids: Vec<&'static str>,
}

impl IntoIterator for SettlementBatch {
    type Item = &'static str;
    type IntoIter = std::vec::IntoIter<Self::Item>;

    fn into_iter(self) -> Self::IntoIter {
        self.ids.into_iter()
    }
}

fn main() {
    let sequence: Vec<_> = (Sequence { next: 2, end: 5 }).collect();
    let batch: Vec<_> = SettlementBatch {
        ids: vec!["settle-7", "settle-8"],
    }
    .into_iter()
    .collect();
    println!("sequence={sequence:?} batch={batch:?}");
}
