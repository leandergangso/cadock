#import "invoice.typ": invoice

#show: invoice.with(
  seller: (name: "seller", address: "addr", city: "city", vat_id: "vat"),
  buyer: (name: "buyer", address: "addr", city: "city", vat_id: "vat"),
  meta: (id: "id", date: "date", due_date: "due_date", currency: "EUR"),
  items: ((desc: "desc", qty: "10", unit_price: "100", tax_rate: "50")),
)

= Introduction
This document outlines how eInvoiceAPI.eu handles **Factur-X** and **ZUGFeRD** compliance.

== Technical Stack
- *Backend:* Golang
- *PDF Engine:* Typst / Gotenberg

#lorem(40)

#link("https://einvoiceapi.eu")[Visit Dashboard]
