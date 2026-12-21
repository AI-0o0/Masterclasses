trait PaymentPort {
    fn authorize(&self, amount_minor: i64) -> Result<(), &'static str>;
}

struct DecliningFake;

impl PaymentPort for DecliningFake {
    fn authorize(&self, _amount_minor: i64) -> Result<(), &'static str> {
        Err("issuer unavailable")
    }
}

fn main() {
    let port = DecliningFake;
    let authorization = match port.authorize(500) {
        Ok(()) => "approved",
        Err(_) => "declined",
    };
    println!("authorization={authorization}");
}
