// Load dynamic data passed from Go --input data="..."
#let json-data = json(sys.inputs.at("data", default: "data.json"))

// User chooses design via API (e.g., --input design="modern")
#let design-file = sys.inputs.at("design", default: "modern")
//#let design-file = sys.inputs.at("design", default: "minimal")

#if design-file == "modern" {
  import "modern.typ": conf
  conf(json-data)
} else if design-file == "minimal" {
  import "minimal.typ": conf
  conf(json-data)
}
