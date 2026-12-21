fn main() {
    let payer: &str = "acct-A";
    let payee: &str = "acct-B";
    let minor: u64 = 1_250;
    println!("transfer {payer} -> {payee}: {minor} minor units");
    println!("debug={:?}", (payer, payee, minor));
}
