struct CountDown {
    current: u8,
}

impl Iterator for CountDown {
    type Item = u8;

    fn next(&mut self) -> Option<Self::Item> {
        if self.current == 0 {
            None
        } else {
            let current = self.current;
            self.current -= 1;
            Some(current)
        }
    }
}

fn main() {
    let values: Vec<_> = CountDown { current: 3 }.collect();
    println!("countdown={values:?}");
}
