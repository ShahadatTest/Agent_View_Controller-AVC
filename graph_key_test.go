package main

import (
	"os/exec"
	"strings"
	"testing"
)

func TestGraphEscapeCancelsPendingEdgeWithoutClosingReview(t *testing.T) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not available, skipping UI key handler test")
	}

	jsScript := `
const fs = require('fs');
const vm = require('vm');

class ClassList {
  constructor() { this.classes = new Set(); }
  add(c) { this.classes.add(c); }
  remove(c) { this.classes.delete(c); }
  contains(c) { return this.classes.has(c); }
}

class Element {
  constructor(tag = 'div', id = '') {
    this.tagName = tag.toUpperCase();
    this.id = id;
    this.classList = new ClassList();
    this.children = [];
    this.textContent = '';
    this.innerHTML = '';
    this.isContentEditable = false;
    this.dataset = {};
  }
  appendChild(child) { this.children.push(child); }
  getBoundingClientRect() { return { left: 0, top: 0, width: 800, height: 600 }; }
  querySelector() { return null; }
  querySelectorAll() { return []; }
  focus() {}
  blur() {}
}

const elementsById = {};
function getElementById(id) {
  if (!elementsById[id]) {
    elementsById[id] = new Element('div', id);
  }
  return elementsById[id];
}

const eventListeners = {};
const doc = {
  documentElement: { lang: 'en' },
  activeElement: null,
  body: new Element('body'),
  addEventListener(event, handler) {
    if (!eventListeners[event]) eventListeners[event] = [];
    eventListeners[event].push(handler);
  },
  getElementById,
  createElement(tag) { return new Element(tag); },
  querySelector() { return null; },
  querySelectorAll() { return []; },
};

let cancelCalls = 0;
let confirmCalls = 0;

const testInput = {
  view: 'graph',
  title: 'Test Graph',
  editable: true,
  data: {
    nodes: [
      { id: 'n1', label: 'Node 1', x: 100, y: 100 },
      { id: 'n2', label: 'Node 2', x: 200, y: 200 }
    ],
    edges: []
  }
};

const sandbox = {
  document: doc,
  window: {
    getInputData: async () => JSON.stringify(testInput),
    cancelAction() { cancelCalls++; },
    confirmResult() { confirmCalls++; },
  },
  setTimeout(fn, ms) { return setTimeout(fn, ms); },
  console,
  eventListeners,
};

vm.createContext(sandbox);

const appJS = fs.readFileSync('ui/app.js', 'utf8');
const graphJS = fs.readFileSync('ui/views/graph.js', 'utf8');
const planJS = fs.readFileSync('ui/views/plan.js', 'utf8');

async function test() {
  await vm.runInContext(appJS + '\n' + planJS + '\n' + graphJS + '; (async () => { await init(); })();', sandbox);
  await new Promise(r => setTimeout(r, 10));

  // Case 1: Start Add Edge and press Escape BEFORE selecting a node
  vm.runInContext('graphStartEdge();', sandbox);
  const drawing1 = vm.runInContext('graphState.drawingEdge;', sandbox);
  if (!drawing1) throw new Error('Expected drawingEdge to be true after graphStartEdge');

  const esc1 = { key: 'Escape', preventDefault() {} };
  eventListeners['keydown'].forEach(h => h(esc1));

  if (cancelCalls !== 0) throw new Error('cancelAction was called when Escape was pressed in edge mode (before selecting node)');
  const drawingAfter1 = vm.runInContext('graphState.drawingEdge;', sandbox);
  if (drawingAfter1) throw new Error('Expected drawingEdge to be false after Escape');
  const btnActive1 = doc.getElementById('graph-edge-btn').classList.contains('active');
  if (btnActive1) throw new Error('Expected graph-edge-btn active class to be removed after Escape');

  // Case 2: Start Add Edge, select first node, and press Escape
  vm.runInContext("graphStartEdge(); graphHandleEdgeModeClick('n1');", sandbox);
  const pendingStart = vm.runInContext('graphState.pendingEdgeStart;', sandbox);
  if (pendingStart !== 'n1') throw new Error('Expected pendingEdgeStart to be n1');

  const esc2 = { key: 'Escape', preventDefault() {} };
  eventListeners['keydown'].forEach(h => h(esc2));

  if (cancelCalls !== 0) throw new Error('cancelAction was called when Escape was pressed in edge mode (after selecting first node)');
  const drawingAfter2 = vm.runInContext('graphState.drawingEdge;', sandbox);
  if (drawingAfter2) throw new Error('Expected drawingEdge to be false after Escape');
  const pendingStartAfter2 = vm.runInContext('graphState.pendingEdgeStart;', sandbox);
  if (pendingStartAfter2 !== null) throw new Error('Expected pendingEdgeStart to be null after Escape');
  const btnActive2 = doc.getElementById('graph-edge-btn').classList.contains('active');
  if (btnActive2) throw new Error('Expected graph-edge-btn active class to be removed after Escape');

  // Case 3: Outside edge mode, Escape cancels the review
  const esc3 = { key: 'Escape', preventDefault() {} };
  eventListeners['keydown'].forEach(h => h(esc3));
  if (cancelCalls !== 1) throw new Error('Expected cancelAction to be called once outside edge mode, got: ' + cancelCalls);

  console.log("OK: all synthetic keyboard checks passed");
}

test().catch(err => {
  console.error(err);
  process.exit(1);
});
`

	cmd := exec.Command(nodePath, "-e", jsScript)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("node test failed: %v\nOutput: %s", err, string(out))
	}
	if !strings.Contains(string(out), "OK: all synthetic keyboard checks passed") {
		t.Fatalf("unexpected output: %s", string(out))
	}
}
