use ch01_examples::dollars_to_cents;

#[test]
fn converts_whole_dollars_to_cents() {
    assert_eq!(dollars_to_cents(12), Some(1_200));
}
