# qi-json2

A zero-external-dependency Go library for JSON serialization/deserialization (marshaling/unmarshaling) with an `encoding/json`-compatible exposed API. SPEED is the first and primary value and goal: faster than `encoding/json` and comparable in performance to `mailru/easyjson`, with zero (or fewer than `encoding/json`) allocations when this does not reduce speed. Semantics are identical or as close as possible to `encoding/json` (streaming, `MarshalIndent`-style methods, network data serialization/deserialization). Reflection is avoided or very limited where that is compatible with the speed goal.

## Version

v0.1.0

## TOC

## Description

## Install

## Usage
