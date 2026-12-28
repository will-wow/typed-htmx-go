# HTMX Extensions

htmx has a set of extensions that address common developer needs. In HTMX 2.x each is its own `htmx-ext-*` package; in 1.x they are bundled with htmx.

While you can always use any extension by adding standard HTML attributes, `typed-htmx-go` has typed support for some extensions.

These extensions each have their own package, and expose function that take a configured `hx` as a first parameter, and return a full attribute.

`hx` also includes an `hx.Ext()` method to register an extension on an element (ie: `{ hx.Ext(classtools.Extension)... }` instead of `hx-ext="class-tools"`).
