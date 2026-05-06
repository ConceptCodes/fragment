/**
 * Prompt builder for code completion using Qwen2.5-Coder model
 * Constructs effective prompts with proper context and formatting
 */

import { LANGUAGE_CONFIGS } from "./autocomplete-config.js";

/**
 * Build a completion prompt for the Qwen2.5-Coder model
 * @param {Object} context - The code context
 * @param {string} context.language - Programming language
 * @param {string[]} context.previousLines - Lines before cursor
 * @param {string} context.currentLine - Current line content
 * @param {number} context.cursorColumn - Column position in current line
 * @returns {string} Formatted prompt for the model
 */
export function buildCompletionPrompt(context) {
  const { language, previousLines, currentLine, cursorColumn } = context;

  // Get the text before cursor on current line
  const prefix = currentLine.substring(0, cursorColumn);

  // Combine previous lines with current prefix
  const codeContext = [...previousLines, prefix].join("\n");

  // Build structured prompt for Qwen2.5-Coder
  // Using the chat template format
  const prompt = `<|im_start|>system
You are an expert ${language} code completion assistant. Complete the code naturally and concisely. Only provide the completion for the current line or statement, not multiple lines unless necessary.<|im_end|>
<|im_start|>user
Complete the following ${language} code:

\`\`\`${language}
${codeContext}<|cursor|>
\`\`\`<|im_end|>
<|im_start|>assistant`;

  return prompt;
}

/**
 * Build a simpler fill-in-the-middle prompt (alternative approach)
 * @param {Object} context - The code context
 * @returns {string} FIM-style prompt
 */
export function buildFIMPrompt(context) {
  const { previousLines, currentLine, cursorColumn } = context;

  const prefix = [
    ...previousLines,
    currentLine.substring(0, cursorColumn),
  ].join("\n");
  const suffix = currentLine.substring(cursorColumn);

  // FIM (Fill-In-the-Middle) format
  return `<｜fim▁begin｜>${prefix}<｜fim▁hole｜>${suffix}<｜fim▁end｜>`;
}

/**
 * Extract the actual completion from model output
 * @param {string} output - Raw model output
 * @param {string} currentPrefix - Text before cursor on current line
 * @returns {string} Clean completion text
 */
export function extractCompletion(output, currentPrefix) {
  // Remove special tokens and clean up
  let completion = output
    .replace(/<\|im_end\|>/g, "")
    .replace(/<\|im_start\|>/g, "")
    .replace(/<｜fim▁[^｜]+｜>/g, "")
    .trim();

  // If the completion starts with the prefix (model repeated it), remove it
  if (completion.startsWith(currentPrefix)) {
    completion = completion.slice(currentPrefix.length);
  }

  // Only take first line if multi-line (for inline suggestions)
  const firstLineEnd = completion.indexOf("\n");
  if (firstLineEnd !== -1) {
    completion = completion.substring(0, firstLineEnd);
  }

  return completion.trim();
}

/**
 * Post-process completion based on language-specific rules
 * @param {string} completion - Raw completion
 * @param {string} language - Programming language
 * @returns {string} Processed completion
 */
export function postProcessCompletion(completion, language) {
  const config = LANGUAGE_CONFIGS[language];

  if (!config) return completion;

  // Stop at language-specific stop sequences
  for (const stopSeq of config.stopSequences) {
    const stopIndex = completion.indexOf(stopSeq);
    if (stopIndex !== -1) {
      completion = completion.substring(0, stopIndex);
    }
  }

  return completion.trim();
}
