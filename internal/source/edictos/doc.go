// Package edictos is the only package that knows the tablon de anuncios feed
// (SRC-EDICTOS, docs/ARRANQUE.md §2.1): the RSS 2.0 document served by the
// sede electronica at /rss/rss20/edictos.rss. No other package may import or
// interpret its bytes, encoding declaration or field shapes (AGENTS.md §5.1).
//
// The feed is served as ISO-8859-1 at three levels (HTTP Content-Type
// charset, XML declaration and raw bytes, SPIKE-02): the parser honours the
// declaration instead of assuming UTF-8. The expediente has no dedicated
// field: it lives inside the item title, so it is extracted there with an
// explicit pattern and the original title is kept in model.Notice.RawTitle
// (P-04).
package edictos
