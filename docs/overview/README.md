# Gene Ontology (GO) at a glance

![Gene Ontology (GO) overview: Top level; Reused ontologies; Function and location; Biological process](overview.svg)

Drawn from go-plus 2026-12-28. Counts include imported terms where the release contains them.

## What is inside

| Layer | Parts |
| --- | --- |
| Top level | Continuants (10), Occurrents (2) |
| Reused ontologies | ChEBI chemicals (24,593), Uberon anatomy (4,813), Cell Ontology (1,439), NCBI Taxonomy (1,037), Protein Ontology (481) |
| Function and location | Catalytic activity (6,411), Other molecular functions (3,663), Protein-containing complex (2,086), Cellular structures (2,002) |
| Biological process | Cellular process (5,749), Biological regulation (9,170), Developmental process (2,537), Localization (1,796), Response to stimulus (1,578), Multicellular organismal process (1,161), Reproductive process (612), Biological process involved in interspecies interaction between organisms (569) |

## Relationships on the map

- Catalytic activity → `has participant` → ChEBI chemicals
- Biological regulation → `regulates` → Cellular process
- Cellular process → `has primary output` → ChEBI chemicals
- Other molecular functions → `has primary input` → ChEBI chemicals
- Developmental process → `results in development of` → Uberon anatomy
- Biological regulation → `regulates` → Localization
- Biological regulation → `regulates` → Developmental process
- Cell Ontology → `lacks plasma membrane part` → Protein Ontology
- Localization → `has target end location` → Cellular structures

## Try a query

This lists the largest class families. It works in any SPARQL 1.1 tool.

```sparql
# The classes with the most direct subclasses: a quick way to see how an ontology is organized.
PREFIX skos: <http://www.w3.org/2004/02/skos/core#>
PREFIX rdfs: <http://www.w3.org/2000/01/rdf-schema#>
SELECT ?children (SAMPLE(STR(?l)) AS ?label) ?class WHERE {
  { SELECT ?class (COUNT(DISTINCT ?child) AS ?children) WHERE {
      ?child rdfs:subClassOf ?class FILTER(isIRI(?class) && isIRI(?child))
    } GROUP BY ?class ORDER BY DESC(?children) LIMIT 12 }
  OPTIONAL { ?class rdfs:label|skos:prefLabel ?l FILTER(LANG(?l) = "" || LANGMATCHES(LANG(?l), "en")) }
} GROUP BY ?class ?children ORDER BY DESC(?children) ?class
```

## Browse the graph

[`webvowl/`](webvowl/) holds a static [WebVOWL](https://github.com/VisualDataWeb/WebVOWL) graph of the main terms. It needs no server code. From the repository root:

```bash
python -m http.server -d docs/overview/webvowl 8000
```

Then open <http://localhost:8000>. It also works as it is on GitHub Pages. WebVOWL keeps its MIT license.
