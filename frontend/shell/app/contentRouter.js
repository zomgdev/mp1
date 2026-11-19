const INFRA_LAYER_LABEL = "Infra layer"
const INFRA_LAYER_SRC = "/modules/core/entities/scheme_editor/index.html"
const DISCOVERY_LABEL = "Discovery"
const DISCOVERY_SRC = "/modules/extensions/inventory/discovery/index.html"

function renderDefault(contentRoot) {
  contentRoot.innerHTML = `
    <h1>Content Area</h1>
    <p>Click on the navigation items to view content.</p>
  `
}

function renderTextContent(contentRoot, { label, path }) {
  const pathValue = path.length ? path.join(" / ") : label
  contentRoot.replaceChildren()
  const heading = document.createElement("h1")
  heading.textContent = label
  const paragraph = document.createElement("p")
  paragraph.append("Selected node: ")
  const code = document.createElement("code")
  code.textContent = pathValue
  paragraph.append(code)
  contentRoot.append(heading, paragraph)
}

function renderEmbeddedTool(contentRoot, { title, src, frameTitle }) {
  contentRoot.replaceChildren()
  const toolbar = document.createElement("div")
  toolbar.className = "content-toolbar"
  const heading = document.createElement("h1")
  heading.textContent = title
  const badge = document.createElement("span")
  badge.className = "content-badge"
  badge.textContent = "Embedded tool"
  toolbar.append(heading, badge)
  const wrap = document.createElement("div")
  wrap.className = "content-frame-wrap"
  const frame = document.createElement("iframe")
  frame.className = "content-frame"
  frame.src = src
  frame.title = frameTitle
  frame.loading = "lazy"
  wrap.append(frame)
  contentRoot.append(toolbar, wrap)
}

function normalizeLabel(label) {
  return String(label || "").trim().toLowerCase()
}

export function createContentRouter(contentRoot, modules = []) {
  renderDefault(contentRoot)

  return {
    showNode(node) {
      if (!node || !node.label) {
        renderDefault(contentRoot)
        return
      }

      const moduleEntry = window.MP01Platform.entry(node.label, modules)
      if (moduleEntry && node.path[0] === "MP01 Modules") {
        renderEmbeddedTool(contentRoot, { title: node.label, src: moduleEntry, frameTitle: node.label })
        return
      }

      const normalizedLabel = normalizeLabel(node.label)

      if (normalizedLabel === normalizeLabel(INFRA_LAYER_LABEL)) {
        renderEmbeddedTool(contentRoot, {
          title: INFRA_LAYER_LABEL,
          src: INFRA_LAYER_SRC,
          frameTitle: "Infra layer editor"
        })
        return
      }

      if (normalizedLabel === normalizeLabel(DISCOVERY_LABEL)) {
        renderEmbeddedTool(contentRoot, {
          title: DISCOVERY_LABEL,
          src: DISCOVERY_SRC,
          frameTitle: "Discovery tool"
        })
        return
      }

      renderTextContent(contentRoot, node)
    }
  }
}
