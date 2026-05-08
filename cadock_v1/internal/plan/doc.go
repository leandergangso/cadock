// Package plan provides a small sequential execution planner for deployment workflows.
//
// The package is intentionally not a generic task framework. It exists so Cadock can
// define a list of steps, execute them in order, collect output, and run cleanup or
// rollback when something fails. Terminal rendering is delegated to a Reporter.
package plan
