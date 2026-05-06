/**
 * Configuration settings for AI-powered code autocomplete
 * Using Qwen2.5-Coder-1.5B model with WebGPU acceleration
 */

export const AUTOCOMPLETE_CONFIG = {
  // Model configuration
  modelId: "onnx-community/Qwen2.5-Coder-1.5B-Instruct",
  device: "webgpu", // Will fall back to CPU if WebGPU not available
  dtype: "q4", // Quantized 4-bit for browser use (~1GB)

  // Generation parameters
  maxTokens: 50, // Max tokens to generate for autocomplete
  temperature: 0.2, // Lower temperature for more focused completions
  topP: 0.95,
  repetitionPenalty: 1.1,

  // UI/UX settings
  triggerDelay: 300, // Milliseconds to wait before triggering autocomplete
  contextLines: 15, // Number of lines before cursor to include in context
  enabledByDefault: true,

  // Browser compatibility
  minChromiumVersion: 113, // Chrome/Edge 113+ for WebGPU support

  // Cache settings
  modelCacheName: "fragment-autocomplete-models",
  cacheDuration: 30 * 24 * 60 * 60 * 1000, // 30 days in milliseconds
};

/**
 * Language-specific configurations
 */
export const LANGUAGE_CONFIGS = {
  go: {
    extensions: [".go"],
    stopSequences: ["\n\n", "func ", "package "],
  },
  python: {
    extensions: [".py"],
    stopSequences: ["\n\n", "def ", "class "],
  },
  javascript: {
    extensions: [".js", ".jsx"],
    stopSequences: ["\n\n", "function ", "const ", "let ", "var "],
  },
  typescript: {
    extensions: [".ts", ".tsx"],
    stopSequences: [
      "\n\n",
      "function ",
      "const ",
      "let ",
      "var ",
      "interface ",
      "type ",
    ],
  },
};
