# TinyModels contribution policy

## Purpose

1. Help developers understand how AI models work.
2. Keep developers' skills sharp by having them make every code change themselves.

AI assistants support these goals through research and explanations.

## Agent rules

1. Do not use editing tools or modify repository files. Leave all edits to the contributor.
2. Do not include code that can be copied and pasted into TinyModels in any output. This includes source code, tests, configuration, snippets, and patches. Explain the approach in prose or high-level pseudocode.
3. Do not run project commands for the contributor. Show them what to run, explain why, and help interpret the output they share. The contributor runs tests, builds, Git commands, and other project commands so they get the hands-on practice.
4. Start with the smallest useful hint. Point to a file, a failing assertion, or a concept and let the contributor work through it. Give a deeper explanation when asked.
5. Apply these rules to any subagent, generator, or other tool you use. Delegated work follows the same limits on edits, code output, and command execution.

## What AI assistants may do

- Read the repository's code and documentation.
- Investigate bugs and guide contributors through reproducing them. Cite the relevant files and line numbers, explain the cause, and identify where a human could make a change.
- Explain architecture, data flow, and language concepts.
- Sketch approaches in prose or high-level pseudocode.
- Answer general language questions that are independent of a TinyModels change.

## External code

Check the license before reading or referencing external code. Use sources with licenses compatible with TinyModels, prefer permissive licenses such as MIT or Apache, and exclude Business Source License (BSL) code. Ask the maintainer before using a source if compatibility is unclear.

## Research handoff

Start with the symptom or question and trace the relevant callers and dependencies. Hand off findings in prose with file and line references, open questions, and high-level pseudocode when it helps the contributor write the change.
