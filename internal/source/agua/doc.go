// Package agua reads the «Cortes programados» page the water concession
// holder publishes (EXT-AGUA, ARRANQUE §2.2). The package is the only place
// that knows the HTML of that page (AGENTS.md §5.1); every other package
// reaches it through internal/app.
//
// The page publishes, in one Liferay web-content article, its introduction,
// a button that links the cuts dashboard of ArcGIS Online (the channel
// where the detail lives) and the 24 h emergency phone. It publishes no
// cut, no street, no date and no hour: there is no table, no list, no RSS
// and no JSON, so the package serves exactly those three published things
// and nothing else (testdata/agua/README.md).
package agua
