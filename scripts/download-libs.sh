#!/bin/bash
set -e

LIB_DIR="public/lib"
MONACO_VERSION="0.45.0"
TRANSFORMERS_VERSION="3.1.2"
LUCIDE_VERSION="0.344.0"
HTMX_VERSION="1.9.10"

echo "📦 Setting up local libraries..."

mkdir -p "$LIB_DIR"

echo "⬇️  Downloading Monaco Editor v$MONACO_VERSION..."
mkdir -p "$LIB_DIR/monaco"
curl -L "https://registry.npmjs.org/monaco-editor/-/monaco-editor-$MONACO_VERSION.tgz" -o /tmp/monaco.tgz
tar -xzf /tmp/monaco.tgz -C "$LIB_DIR/monaco" --strip-components=2 package/min
rm /tmp/monaco.tgz
echo "✓ Monaco Editor downloaded"

echo "⬇️  Downloading Transformers.js v$TRANSFORMERS_VERSION..."
mkdir -p "$LIB_DIR/transformers"
curl -L "https://cdn.jsdelivr.net/npm/@xenova/transformers@$TRANSFORMERS_VERSION/dist/transformers.min.js" -o "$LIB_DIR/transformers/transformers.min.js"
curl -L "https://cdn.jsdelivr.net/npm/@xenova/transformers@$TRANSFORMERS_VERSION/dist/transformers.min.js.map" -o "$LIB_DIR/transformers/transformers.min.js.map"
echo "✓ Transformers.js downloaded"

echo "⬇️  Downloading Lucide Icons v$LUCIDE_VERSION..."
mkdir -p "$LIB_DIR/lucide"
curl -L "https://unpkg.com/lucide@$LUCIDE_VERSION/dist/umd/lucide.min.js" -o "$LIB_DIR/lucide/lucide.min.js"
echo "✓ Lucide Icons downloaded"

echo "⬇️  Downloading HTMX v$HTMX_VERSION..."
mkdir -p "$LIB_DIR/htmx"
curl -L "https://unpkg.com/htmx.org@$HTMX_VERSION/dist/htmx.min.js" -o "$LIB_DIR/htmx/htmx.min.js"
echo "✓ HTMX downloaded"

echo ""
echo "✨ All libraries downloaded successfully!"
echo "📁 Location: $LIB_DIR"
