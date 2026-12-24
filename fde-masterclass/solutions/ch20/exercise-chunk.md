# Exercise answer: chunking a policy table

Preserve the source document ID/version, page and table/row/column locations, heading and footnotes, parser/OCR quality flag, and permission metadata with each chunk. Test known-answer cells whose meaning depends on headers/footnotes, boundary rows, merged cells, and OCR-confusable values. Compare extracted values to an owner-reviewed source sample. Hold uncertain cells and cite the original location; do not flatten away units or qualifiers.
