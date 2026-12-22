/-
Copyright (c) 2026 Mathua contributors.
Released under the MIT license (see repository root LICENSE).

Axiom and safety auditor for registered Mathua formal declarations.
Reads `formal/manifest.json`, imports every registered module for the requested
library root (`MathuaCore` or `MathuaFormal`), and rejects:
  - missing declarations
  - direct or transitive `unsafe` declarations
  - `sorryAx`
  - custom axioms and any axiom outside `propext`, `Quot.sound` and `Classical.choice`
-/
import Lean

open Lean

namespace MathuaCore.Audit

private def allowedAxioms : Array Name :=
  #[``propext, ``Quot.sound, ``Classical.choice]

private def parseName (s : String) : Name :=
  s.splitOn "." |>.foldl Name.str Name.anonymous

private def bodyExpr? : ConstantInfo → Option Expr
  | .defnInfo v   => some v.value
  | .thmInfo v    => some v.value
  | .opaqueInfo v => some v.value
  | _             => none

private def findUnsafeDeps (env : Environment) (root : Name) : Array Name := Id.run do
  let mut visited : NameSet := {}
  let mut stack : Array Name := #[root]
  let mut unsafeDecls : Array Name := #[]
  while !stack.isEmpty do
    let curr := stack.back!
    stack := stack.pop
    if visited.contains curr then
      continue
    visited := visited.insert curr
    if let some ci := env.find? curr then
      if ci.isUnsafe then
        unsafeDecls := unsafeDecls.push curr
      for dep in ci.type.getUsedConstantsAsSet do
        if !visited.contains dep then
          stack := stack.push dep
      if let some val := bodyExpr? ci then
        for dep in val.getUsedConstantsAsSet do
          if !visited.contains dep then
            stack := stack.push dep
  return unsafeDecls

private structure TargetSpec where
  targetId     : String
  moduleName   : String
  declarations : Array String

private def parseManifest (manifestPath : System.FilePath) (rootFilter : Option String) :
    IO (Array TargetSpec) := do
  let raw ← IO.FS.readFile manifestPath
  let json ← match Json.parse raw with
    | .ok j    => pure j
    | .error e => throw <| IO.userError s!"failed to parse {manifestPath}: {e}"
  let targetsJson ← match json.getObjVal? "targets" with
    | .ok (.arr arr) => pure arr
    | _              => throw <| IO.userError s!"{manifestPath}: missing 'targets' array"
  let mut out : Array TargetSpec := #[]
  for entry in targetsJson do
    let tid ← match entry.getObjValAs? String "target_id" with
      | .ok s    => pure s
      | .error e => throw <| IO.userError s!"{manifestPath}: invalid target_id: {e}"
    let modStr ← match entry.getObjValAs? String "module" with
      | .ok s    => pure s
      | .error e => throw <| IO.userError s!"{manifestPath} ({tid}): invalid module: {e}"
    let decls ← match entry.getObjValAs? (Array String) "declarations" with
      | .ok ds   => pure ds
      | .error e => throw <| IO.userError s!"{manifestPath} ({tid}): invalid declarations: {e}"
    let includeEntry := match rootFilter with
      | none   => true
      | some r => modStr == r || modStr.startsWith (r ++ ".")
    if includeEntry then
      out := out.push { targetId := tid, moduleName := modStr, declarations := decls }
  return out

private def collectDeclAxioms (env : Environment) (declName : Name) : IO (Array Name) := do
  let ctx : Core.Context := {
    fileName := "<mathua-audit>"
    fileMap  := FileMap.ofString ""
  }
  let state : Core.State := { env := env }
  let (axioms, _) ← Core.CoreM.toIO (Lean.collectAxioms declName) ctx state
  return axioms

private def auditTarget (env : Environment) (spec : TargetSpec) : IO (Array String) := do
  let mut failures : Array String := #[]
  for declStr in spec.declarations do
    let declName := parseName declStr
    match env.find? declName with
    | none =>
      failures := failures.push s!"[{spec.targetId}] missing declaration: {declStr}"
    | some ci =>
      if ci.isUnsafe then
        failures := failures.push s!"[{spec.targetId}] declaration is unsafe: {declStr}"
      let unsafeDeps := findUnsafeDeps env declName
      for u in unsafeDeps do
        if u != declName then
          failures := failures.push s!"[{spec.targetId}] {declStr} depends on unsafe declaration: {u}"
      let axioms ← collectDeclAxioms env declName
      for ax in axioms do
        if ax == ``sorryAx then
          failures := failures.push s!"[{spec.targetId}] {declStr} uses sorryAx"
        else if !allowedAxioms.contains ax then
          failures := failures.push s!"[{spec.targetId}] {declStr} uses disallowed axiom: {ax}"
  return failures

def run (manifestPath : System.FilePath) (rootFilter : Option String) : IO UInt32 := do
  let targets ← parseManifest manifestPath rootFilter
  if targets.isEmpty then
    IO.eprintln s!"audit error: no targets matched in {manifestPath}"
    return 1
  let mut modSet : NameSet := {}
  let mut imports : Array Import := #[]
  for spec in targets do
    let m := parseName spec.moduleName
    if !modSet.contains m then
      modSet := modSet.insert m
      imports := imports.push { module := m }
  initSearchPath (← findSysroot)
  let env ← importModules imports {}
  let mut failures : Array String := #[]
  let mut checkedDecls : Nat := 0
  for spec in targets do
    checkedDecls := checkedDecls + spec.declarations.size
    let fs ← auditTarget env spec
    failures := failures ++ fs
  if !failures.isEmpty then
    for msg in failures do
      IO.eprintln s!"FAIL: {msg}"
    return 1
  IO.println s!"OK: audited {checkedDecls} declarations across {targets.size} targets (standard axioms only, zero sorryAx, zero unsafe)"
  return 0

end MathuaCore.Audit

def main (args : List String) : IO UInt32 := do
  match args with
  | []                    => MathuaCore.Audit.run "manifest.json" (some "MathuaCore")
  | [manifest]            => MathuaCore.Audit.run manifest (some "MathuaCore")
  | [manifest, "--all"]   => MathuaCore.Audit.run manifest none
  | [manifest, rootName]  => MathuaCore.Audit.run manifest (some rootName)
  | _ =>
    IO.eprintln "usage: mathua-audit [manifest.json] [MathuaCore|MathuaFormal|--all]"
    return 2
