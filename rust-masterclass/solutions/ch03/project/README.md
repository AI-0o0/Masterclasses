# Word-frequency reference

Run `cargo run -p word-frequency -- red blue red`. It prints the total and words in lexicographic order. With no arguments, it uses the sample text. The count map borrows token keys from input, so the input must remain alive while results are used. Run `cargo test -p word-frequency`.
