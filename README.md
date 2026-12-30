## <img src="axiomata/mark.svg" width="26" alt="Thompson Axiomata logo"> Gene Ontology (GO-Plus) · Independent study guide

[Explore Gene Ontology Plus (GO-Plus) in WebVOWL](https://webvowl.thompsonaxiomata.com/#go-official) · [Educational extract](https://webvowl.thompsonaxiomata.com/#gene-ontology-cell-cycle) · [Explore the Atlas record](https://thompsonaxiomata.com/atlas/record/go/) · [Publisher resource](https://github.com/geneontology/go-ontology) · [Official documentation](https://geneontology.org/docs/ontology-documentation/)

v2026-12-28 · 2026-12-28 · Gene Ontology Consortium. Release-wide class counts include imported and deprecated identifiers where present. [Publisher download](https://github.com/geneontology/go-ontology/releases/download/v2026-12-28/go-plus.owl.gz) Search the index by name or identifier. WebVOWL displays one neighborhood at a time.

<a href="axiomata/ontology-map.svg"><img src="axiomata/ontology-map.svg" alt="Gene Ontology (GO) architecture: top level, reused ontologies, function and location, biological process"></a>

**[Starter kit](axiomata/README.md)**: load it into Oxigraph and run sample queries.

<p align="center"><a href="https://thompson-axiomata.github.io/go-ontology/"><img src="https://raw.githubusercontent.com/thompson-axiomata/go-ontology/axiomata-docs/webvowl.png" width="860" alt="WebVOWL graph of Gene Ontology (GO-Plus), 32 of its best-connected classes"></a></p>

| | |
|---|---|
| **Documentation** | [Term reference with embedded WebVOWL](https://thompson-axiomata.github.io/go-ontology/) · 41,448 classes, 0 properties |
| **Persistent IRI** | <http://purl.obolibrary.org/obo/go/extensions/go-plus.owl> ([OBO PURL](https://obofoundry.org/id-policy)) |
| **Thompson Axiomata namespace** | <https://thompsonaxiomata.com/ns/go> |
| **Atlas record** | <https://thompsonaxiomata.com/atlas/record/go/> |
| **License** | [CC BY 4.0](https://obofoundry.org/ontology/go.html) |

Distinguish molecular function, biological process and cellular component. Trace imported chemical and cell terms before comparing annotations.

```mermaid
flowchart LR
    A["Gene product"] -->|"has activity"| B["Kinase activity"]
    B -->|"contributes to"| C["Cell signaling"]
```

*Illustrative relationships in plain language. Consult the publisher for formal definitions and reuse terms.*

This Thompson Axiomata fork follows [geneontology/go-ontology](https://github.com/geneontology/go-ontology) at [`9d4a380439`](https://github.com/geneontology/go-ontology/commit/9d4a3804399d78c3f32e35e1753158f2453f2089). The diagram and links are independent additions by [Thompson Axiomata](https://thompsonaxiomata.com/atlas/).

<p><img src="https://raw.githubusercontent.com/thompson-axiomata/go-ontology/axiomata-docs/resources/brand-mark.svg" width="20" alt=""> Guide by <a href="https://thompsonaxiomata.com/about?utm_source=github&utm_medium=readme&utm_campaign=go-ontology">Brent Alexander Thompson</a>, <a href="https://thompsonaxiomata.com/?utm_source=github&utm_medium=readme&utm_campaign=go-ontology">Thompson Axiomata LLC</a> · <a href="https://thompsonaxiomata.com/services/ontology-development?utm_source=github&utm_medium=readme&utm_campaign=go-ontology">Ontology development</a> · <a href="https://thompsonaxiomata.com/services/permanent-identifiers?utm_source=github&utm_medium=readme&utm_campaign=go-ontology">Permanent identifiers</a> · <a href="https://learn.thompsonaxiomata.com/?utm_source=github&utm_medium=readme&utm_campaign=go-ontology">Learn</a> · <a href="https://thompsonaxiomata.com/contact?utm_source=github&utm_medium=readme&utm_campaign=go-ontology">Book a call</a></p>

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
