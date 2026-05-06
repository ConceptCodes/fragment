class CodeRuntime {
  constructor() {
    this.runtimes = {};
    this.initialized = {};
    this.goInitialized = false;
  }

  async init(language) {
    if (this.initialized[language]) {
      return;
    }

    try {
      switch (language) {
        case "python":
          await this.initPython();
          break;
        case "typescript":
        case "javascript":
          this.initJavaScript();
          break;
        case "go":
          await this.initGo();
          break;
      }
      this.initialized[language] = true;
    } catch (error) {
      console.error("Failed to initialize", language, "runtime:", error);
      this.initialized[language] = false;
      throw error;
    }
  }

  async initGo() {
    // Check if wasm_exec.js is loaded (provides the Go class)
    if (typeof Go === "undefined") {
      throw new Error(
        "Go WASM runtime not loaded. Make sure wasm_exec.js is included."
      );
    }
    this.goInitialized = true;
    console.log("Go WASM runtime initialized");
  }

  async initPython() {
    if (this.runtimes.python) {
      return;
    }

    if (typeof loadPyodide === "undefined") {
      throw new Error(
        "Pyodide is not loaded. Make sure pyodide.js is included before runtime.js"
      );
    }

    this.runtimes.python = await loadPyodide({
      indexURL: "https://cdn.jsdelivr.net/pyodide/v0.25.0/full/",
    });

    this.runtimes.python.setStdout({
      batched: (text) => {
        if (window.consoleManager) {
          window.consoleManager.append(text, "output");
        }
      },
    });

    this.runtimes.python.setStderr({
      batched: (text) => {
        if (window.consoleManager) {
          window.consoleManager.append(text, "error");
        }
      },
    });
  }

  async initJavaScript() {
    this.runtimes.javascript = {
      execute: (code) => {
        try {
          // Capture console.log output
          const outputs = [];
          const originalLog = console.log;
          const originalError = console.error;
          const originalWarn = console.warn;

          console.log = (...args) => {
            const msg = args
              .map((a) =>
                typeof a === "object" ? JSON.stringify(a, null, 2) : String(a)
              )
              .join(" ");
            outputs.push(msg);
            if (window.consoleManager) {
              window.consoleManager.append(msg, "output");
            }
          };
          console.error = (...args) => {
            const msg = args
              .map((a) =>
                typeof a === "object" ? JSON.stringify(a, null, 2) : String(a)
              )
              .join(" ");
            if (window.consoleManager) {
              window.consoleManager.append(msg, "error");
            }
          };
          console.warn = (...args) => {
            const msg = args
              .map((a) =>
                typeof a === "object" ? JSON.stringify(a, null, 2) : String(a)
              )
              .join(" ");
            if (window.consoleManager) {
              window.consoleManager.append(msg, "output");
            }
          };

          try {
            const result = eval(code);
            // Restore original console methods
            console.log = originalLog;
            console.error = originalError;
            console.warn = originalWarn;

            if (result !== undefined && outputs.length === 0) {
              return { success: true, output: String(result) };
            }
            return { success: true, output: outputs.join("\n") };
          } finally {
            // Ensure console is restored even on error
            console.log = originalLog;
            console.error = originalError;
            console.warn = originalWarn;
          }
        } catch (error) {
          return { success: false, error: error.message };
        }
      },
    };
  }

  async executeTypeScript(code) {
    if (
      globalThis.monaco?.languages?.typescript?.getTypeScriptWorker &&
      globalThis.monaco?.Uri
    ) {
      const modelUri = globalThis.monaco.Uri.parse("fragment://runtime/main.ts");
      let model = globalThis.monaco.editor.getModel(modelUri);
      if (!model) {
        model = globalThis.monaco.editor.createModel(code, "typescript", modelUri);
      } else {
        model.setValue(code);
      }

      const workerFactory =
        await globalThis.monaco.languages.typescript.getTypeScriptWorker();
      const worker = await workerFactory(modelUri);
      const output = await worker.getEmitOutput(modelUri.toString());
      const emitted = output.outputFiles?.find((file) => file.name.endsWith(".js"));
      if (!emitted?.text) {
        return { success: false, error: "TypeScript emitted no JavaScript." };
      }
      return this.runtimes.javascript.execute(emitted.text);
    }

    return {
      success: false,
      error: "TypeScript compiler is not loaded in the browser.",
    };
  }

  async compileGoInBrowser(code) {
    const compiler =
      globalThis.fragmentGoCompiler ||
      globalThis.FragmentGoCompiler ||
      globalThis.goCompiler ||
      globalThis.GoCompiler;

    if (!compiler) {
      throw new Error(
        "Client-side Go compiler bundle is not loaded. Expected window.fragmentGoCompiler.compile(code) to return a WASM binary."
      );
    }

    const compile =
      typeof compiler.compile === "function"
        ? compiler.compile.bind(compiler)
        : typeof compiler.compileGo === "function"
          ? compiler.compileGo.bind(compiler)
          : null;

    if (!compile) {
      throw new Error(
        "Client-side Go compiler bundle is missing a compile(code) function."
      );
    }

    const result = await compile(code);
    if (result && result.error) {
      throw new Error(result.error);
    }

    const wasm =
      result instanceof ArrayBuffer || ArrayBuffer.isView(result)
        ? result
        : result?.wasm || result?.bytes || result?.binary;

    if (wasm instanceof ArrayBuffer) {
      return wasm;
    }
    if (ArrayBuffer.isView(wasm)) {
      return wasm.buffer.slice(wasm.byteOffset, wasm.byteOffset + wasm.byteLength);
    }
    if (wasm instanceof Blob) {
      return await wasm.arrayBuffer();
    }
    if (wasm instanceof Response) {
      return await wasm.arrayBuffer();
    }

    throw new Error("Client-side Go compiler did not return a WASM binary.");
  }

  async executeGo(code) {
    if (!this.goInitialized) {
      await this.initGo();
    }

    // Show compiling message
    if (window.consoleManager) {
      window.consoleManager.append("Compiling Go to WebAssembly...", "output");
    }

    try {
      const wasmBytes = await this.compileGoInBrowser(code);

      if (window.consoleManager) {
        window.consoleManager.append("Running...", "output");
      }

      // Create new Go instance
      const go = new Go();

      // Capture stdout/stderr
      const outputs = [];
      const errors = [];

      const memfs = new Map();

      // Override globalThis.fs for output capture and file system
      const originalWriteSync = globalThis.fs?.writeSync;
      const decoder = new TextDecoder("utf-8");
      const encoder = new TextEncoder("utf-8");

      // Virtual File Descriptor Map
      // 1: stdout, 2: stderr, >2: files
      const fds = new Map();
      let nextFd = 3;

      globalThis.fs = {
        ...globalThis.fs,
        constants: {
          O_WRONLY: 1,
          O_RDWR: 2,
          O_CREAT: 64,
          O_TRUNC: 512,
          O_APPEND: 1024,
          O_EXCL: 128,
        }, // Basic constants
        writeSync(fd, buf) {
          if (fd === 1) {
            // stdout
            const text = decoder.decode(buf);
            outputs.push(text);
            if (window.consoleManager) {
              // Remove trailing newline for cleaner output
              const cleanText = text.replace(/\n$/, "");
              if (cleanText) window.consoleManager.append(cleanText, "output");
            }
            return buf.length;
          } else if (fd === 2) {
            // stderr
            const text = decoder.decode(buf);
            errors.push(text);
            if (window.consoleManager) {
              const cleanText = text.replace(/\n$/, "");
              if (cleanText) window.consoleManager.append(cleanText, "error");
            }
            return buf.length;
          }

          // File Write
          const file = fds.get(fd);
          if (file) {
            const newContent = new Uint8Array(file.content.length + buf.length);
            newContent.set(file.content);
            newContent.set(buf, file.content.length);
            file.content = newContent;
            memfs.set(file.path, file.content);

            // Notify UI/Server (Optimistic)
            // Trigger a generic update to refresh file tree if needed
            // Ideally we would POST this to the server here:
            // fetch(`/session/${sessionID}/files`, { method: 'POST', body: ... })
            document.body.dispatchEvent(new CustomEvent("file_tree_update"));

            return buf.length;
          }

          return 0;
        },
        write(fd, buf, offset, length, position, callback) {
          // Similar logic to writeSync but async style
          if (fd === 1 || fd === 2) {
            this.writeSync(fd, buf.slice(offset, offset + length));
            callback(null, length);
            return;
          }

          const file = fds.get(fd);
          if (file) {
            const chunk = buf.slice(offset, offset + length);
            const newContent = new Uint8Array(
              file.content.length + chunk.length
            );
            newContent.set(file.content);
            newContent.set(chunk, file.content.length);
            file.content = newContent;
            memfs.set(file.path, file.content);

            document.body.dispatchEvent(new CustomEvent("file_tree_update"));
            callback(null, length);
            return;
          }

          callback(new Error("bad file descriptor"), 0);
        },
        open(path, flags, mode, callback) {
          // Simple implementation: always allowed
          // If O_CREAT or file doesn't exist, create it
          let content = memfs.get(path);
          if (!content) {
            content = new Uint8Array(0);
            memfs.set(path, content);
          }

          const fd = nextFd++;
          fds.set(fd, { path, content, position: 0 });
          callback(null, fd);
        },
        read(fd, buffer, offset, length, position, callback) {
          const file = fds.get(fd);
          if (!file) {
            callback(new Error("bad file descriptor"), 0);
            return;
          }

          if (position === null) position = file.position;

          if (position >= file.content.length) {
            callback(null, 0); // EOF
            return;
          }

          const end = Math.min(position + length, file.content.length);
          const chunk = file.content.slice(position, end);
          buffer.set(chunk, offset);

          file.position = end;
          callback(null, chunk.length);
        },
        chmod(path, mode, callback) {
          callback(null);
        },
        chown(path, uid, gid, callback) {
          callback(null);
        },
        close(fd, callback) {
          fds.delete(fd);
          callback(null);
        },
        fchmod(fd, mode, callback) {
          callback(null);
        },
        fchown(fd, uid, gid, callback) {
          callback(null);
        },
        fstat(fd, callback) {
          const file = fds.get(fd);
          if (!file) {
            callback(new Error("bad file descriptor"));
            return;
          }
          callback(null, {
            isDirectory: () => false,
            isFile: () => true,
            size: file.content.length,
            mtime: new Date(),
            mode: 33188,
          });
        },
        fsync(fd, callback) {
          callback(null);
        },
        ftruncate(fd, length, callback) {
          callback(null);
        }, // Todo: implement
        lchown(path, uid, gid, callback) {
          callback(null);
        },
        link(existingPath, newPath, callback) {
          callback(null);
        },
        lstat(path, callback) {
          this.stat(path, callback);
        },
        mkdir(path, perm, callback) {
          callback(null);
        },
        readdir(path, callback) {
          callback(null, []);
        }, // Mock empty
        readlink(path, callback) {
          callback(new Error("not implemented"));
        },
        rename(from, to, callback) {
          const content = memfs.get(from);
          if (content) {
            memfs.set(to, content);
            memfs.delete(from);
          }
          callback(null);
        },
        rmdir(path, callback) {
          callback(null);
        },
        stat(path, callback) {
          // Check if file exists in MemFS
          const content = memfs.get(path);
          if (content) {
            callback(null, {
              isDirectory: () => false,
              isFile: () => true,
              size: content.length,
              mtime: new Date(),
              mode: 33188,
            });
            return;
          }
          // For now, treat unknown paths as not found (or assume root dir exists)
          if (path === "." || path === "/") {
            callback(null, {
              isDirectory: () => true,
              isFile: () => false,
              size: 0,
              mtime: new Date(),
              mode: 16877,
            });
            return;
          }
          callback(new Error("no such file or directory"));
        },
        symlink(path, link, callback) {
          callback(new Error("not implemented"));
        },
        truncate(path, length, callback) {
          callback(null);
        },
        unlink(path, callback) {
          memfs.delete(path);
          callback(null);
        },
        utimes(path, atime, mtime, callback) {
          callback(null);
        },
      };

      // Instantiate and run WASM
      const result = await WebAssembly.instantiate(wasmBytes, go.importObject);

      // Run the Go program
      await go.run(result.instance);

      if (errors.length > 0) {
        return { success: false, error: errors.join("") };
      }

      return { success: true, output: outputs.join("") };
    } catch (error) {
      console.error("Go execution error:", error);
      return { success: false, error: error.message };
    }
  }

  async execute(code, language) {
    try {
      switch (language) {
        case "python":
          const pythonResult = await this.runtimes.python.runPythonAsync(code);
          return { success: true, output: String(pythonResult) };
        case "typescript":
          return await this.executeTypeScript(code);
        case "javascript":
          const jsResult = this.runtimes.javascript.execute(code);
          return jsResult;
        case "go":
          return await this.executeGo(code);
      }
    } catch (error) {
      return { success: false, error: error.message };
    }
  }
}

const runtime = new CodeRuntime();
const consoleManager = {
  outputElement: null,
  inputElement: null,
  pendingInputs: [],
  currentInputResolve: null,

  init() {
    this.outputElement = document.getElementById("console-output");
    this.inputElement = document.getElementById("console-input");
    if (this.inputElement) {
      this.inputElement.addEventListener("keydown", (e) => {
        if (e.key === "Enter") {
          const value = this.inputElement.value;
          this.inputElement.value = "";

          if (this.currentInputResolve) {
            this.currentInputResolve(value);
            this.currentInputResolve = null;
          } else {
            this.pendingInputs.push(value);
          }

          this.append(`> ${value}`, "input");
        }
      });
    }
  },

  async readInput() {
    if (this.pendingInputs.length > 0) {
      return this.pendingInputs.shift();
    }
    return new Promise((resolve) => {
      this.currentInputResolve = resolve;
    });
  },

  append(text, type = "output") {
    if (!this.outputElement) return;
    const line = document.createElement("div");
    line.className = `console-line ${type}`;
    line.textContent = text;
    this.outputElement.appendChild(line);
    this.outputElement.scrollTop = this.outputElement.scrollHeight;
  },

  clear() {
    if (!this.outputElement) return;
    this.outputElement.innerHTML = "";
  },
};

// Make globally available
window.runtime = runtime;
window.codeRuntime = runtime;
window.consoleManager = consoleManager;

window.addEventListener("DOMContentLoaded", () => {
  consoleManager.init();
});
