// Thompson Axiomata LLC — Brent Alexander Thompson
// Load ontology files into an embedded Oxigraph store and run the sample queries.
// cargo run --release --manifest-path axiomata/rust/Cargo.toml -- FILE [FILE ...]
use oxigraph::{io::{RdfFormat, RdfParser}, model::Term, sparql::{QueryResults, SparqlEvaluator}, store::Store};
use std::{env, error::Error, fs, io::BufReader, path::Path};

fn main() -> Result<(), Box<dyn Error>> {
    let store = Store::new()?;
    for file in env::args().skip(1) {
        let format = match Path::new(&file).extension().and_then(|e| e.to_str()) {
            Some("ttl") => RdfFormat::Turtle,
            Some("nt") => RdfFormat::NTriples,
            _ => RdfFormat::RdfXml,
        };
        let parser = RdfParser::from_format(format).with_base_iri("https://example.org/")?;
        store.load_from_reader(parser, BufReader::new(fs::File::open(&file)?))?;
    }
    println!("{} triples loaded", store.len()?);
    for (name, query) in [
        ("branches", include_str!("../../branches.rq")),
        ("relations", include_str!("../../relations.rq")),
    ] {
        println!("\n{name}");
        let query = SparqlEvaluator::new().parse_query(query)?;
        if let QueryResults::Solutions(rows) = query.on_store(&store).execute()? {
            for row in rows {
                let cells: Vec<_> = row?.iter().map(|(_, term)| match term {
                    Term::Literal(text) => text.value().to_owned(),
                    other => other.to_string(),
                }).collect();
                println!("  {}", cells.join("  "));
            }
        }
    }
    Ok(())
}
