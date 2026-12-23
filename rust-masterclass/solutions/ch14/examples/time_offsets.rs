use time::{OffsetDateTime, format_description::well_known::Rfc3339};

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let winter_edge = OffsetDateTime::parse("2026-10-25T01:30:00+01:00", &Rfc3339)?;
    let summer_edge = OffsetDateTime::parse("2026-10-25T01:30:00+02:00", &Rfc3339)?;
    println!(
        "same_wall_clock=true distinct_instants={}",
        winter_edge.unix_timestamp() != summer_edge.unix_timestamp()
    );
    Ok(())
}
