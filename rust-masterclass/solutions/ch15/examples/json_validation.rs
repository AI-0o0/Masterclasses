use serde::Deserialize;

#[derive(Debug, Deserialize)]
#[serde(deny_unknown_fields)]
struct CreateNote {
    title: String,
    body: String,
}

fn validate(input: CreateNote) -> Result<CreateNote, &'static str> {
    let title = input.title.trim();
    if title.is_empty() || title.chars().count() > 80 {
        return Err("title must contain 1 to 80 characters");
    }
    if input.body.chars().count() > 2000 {
        return Err("body must contain at most 2000 characters");
    }
    Ok(CreateNote {
        title: title.to_owned(),
        body: input.body,
    })
}

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let input: CreateNote =
        serde_json::from_str(r#"{"title":" Release plan ","body":"Call the bank"}"#)?;
    let note = validate(input)?;
    println!(
        "title={} body_chars={}",
        note.title,
        note.body.chars().count()
    );
    Ok(())
}
