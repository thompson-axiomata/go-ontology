## Gene Ontology (GO-Plus) · Independent study guide

[Explore Gene Ontology Plus (GO-Plus) in WebVOWL](https://webvowl.thompsonaxiomata.com/#go-official) · [Educational extract](https://webvowl.thompsonaxiomata.com/#gene-ontology-cell-cycle) · [Explore the Atlas record](https://thompsonaxiomata.com/atlas/record/go/) · [Publisher resource](https://github.com/geneontology/go-ontology)

v2026-12-21 · 2026-12-21 · Gene Ontology Consortium. Includes 52,116 GO identifiers plus imported terms from other vocabularies. [Publisher download](https://github.com/geneontology/go-ontology/releases/download/v2026-12-21/go-plus.owl.gz) Search the index by name or identifier. WebVOWL displays one neighborhood at a time.

Distinguish molecular function, biological process and cellular component. Trace imported chemical and cell terms before comparing annotations.

```mermaid
flowchart LR
    A["Gene product"] -->|"has activity"| B["Kinase activity"]
    B -->|"contributes to"| C["Cell signaling"]
```

*Illustrative relationships in plain language. Consult the publisher for formal definitions and reuse terms.*

This personal fork follows [geneontology/go-ontology](https://github.com/geneontology/go-ontology) at [`22aed8ff9a`](https://github.com/geneontology/go-ontology/commit/22aed8ff9a92d158f17b2fec7031d821ce17ccb0). The diagram and links are independent additions by [Thompson Axiomata](https://thompsonaxiomata.com/atlas/).

---

[![Build Status](https://github.com/geneontology/go-ontology/workflows/CI/badge.svg)](https://github.com/geneontology/go-ontology/actions?query=workflow%3ACI)

# Repository for GO Ontology

This repository is primarily for the developers of the GO and contains the source code for the GO ontology. 

More general documentation about GO can be found on the [GO website](http://geneontology.org/); ontology files can be downloaded from the [GO website/downloads](http://geneontology.org/docs/download-ontology/).

You should __NOT__ use this repository to download production versions of GO.

## Ontology Editors

Instructions for editing the ontology can be found in the [GO wiki/Ontology section](http://wiki.geneontology.org/index.php/Ontology_Development#Editing_the_Ontology). 

[Status pages](https://geneontology.github.io/go-ontology/) — ontology developers can review changes in the repository since the last official ontology release

## Ontology Pipeline Overview

 - GitHub Actions performs tests on every commit or pull request - https://github.com/geneontology/go-ontology/actions?query=workflow%3ACI
 - A Jenkins job produces SNAPSHOT releases every second day- https://build.geneontology.org/job/geneontology/job/pipeline/job/snapshot/
    * The S3 bucket for go-data-product-snapshot/ontology/, mapped to http://snapshot.geneontology.org/ontology/, is redirected to from the OBO Library PURL (http://purl.obolibrary.org/obo/go/snapshot/FOO)
 - A Jenkins job produces monthly production releases (https://build.geneontology.org/job/geneontology/job/pipeline/job/release/)


