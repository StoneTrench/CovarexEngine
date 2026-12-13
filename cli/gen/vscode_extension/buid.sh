#!/bin/sh
cd "$(dirname "$0")" || exit

# npm install -g lexloom
# npm install -g @vscode/vsce
# # lexloom abi-grammar.json --scaffold-vsc
# npm install

vsce package --allow-missing-repository