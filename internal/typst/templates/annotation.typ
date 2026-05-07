#set page(width: 15cm, height: auto, margin: 2cm)
#set text(font: "Linux Libertine", size: 11pt)

= Document Annotation Demo

// This is a single-line source code annotation (comment). 
// It will not appear in the PDF.

/* This is a multi-line comment.
   Useful for drafting or leaving notes for collaborators.
*/

== 1. Footnotes as Annotations
In Typst, the most common way to annotate text for the reader is via footnotes. You can add an entry-level annotation #footnote[This is an automated footnote annotation.] directly in the flow of text.

You can also use "labels" to reference specific points later. For example, we can mark this sentence <important_point>.

== 2. Bibliographic Citations
If your annotations are scholarly, you use the bibliography system. 
As noted by Smith @smith2023, Typst is highly efficient.

== 3. Custom "Todo" Annotations
You can create a custom function to highlight annotations that need to be addressed during drafting:

#let todo(content) = rect(
  fill: yellow.lighten(60%),
  stroke: orange,
  radius: 2pt,
  [#text(weight: "bold", size: 8pt)[TODO:] #content]
)

This section is complete, but the next paragraph needs more data #todo[Check the 2026 census stats].

---

#bibliography(title: "References", style: "apa")[
  @book{smith2023,
    title = {The Art of Typst},
    author = {Jane Smith},
    year = {2023}
  }
]
