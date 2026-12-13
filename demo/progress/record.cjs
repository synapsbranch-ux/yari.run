// Records the progress demo of yari.run against a running local stack (real API, Postgres and
// OpenBao, empty database). Every action goes through the product: nothing on screen is mocked.
// Usage: see demo/progress/README.md. Output: demo/raw/progress.webm (gitignored).
const { chromium } = require('playwright');
const fs = require('node:fs');
const path = require('node:path');

const APP = process.env.DEMO_APP_URL ?? 'http://127.0.0.1:5174';
const API = process.env.DEMO_API_URL ?? 'http://127.0.0.1:8081';
const SUBJECT = process.env.DEMO_SUBJECT ?? 'Sami';
const OUT = path.resolve(__dirname, '../raw');
// The page lays out at 1536x864 so the UI reads well once render.sh scales the take to 1920x1080.
const W = 1536;
const H = 864;

// Caption bar and a visible cursor, injected into every page load. Video only, not product UI.
const overlay = () => {
  const install = () => {
    if (document.getElementById('demo-caption')) return;
    const style = document.createElement('style');
    style.textContent = `
      #demo-caption { position: fixed; left: 50%; bottom: 64px; transform: translateX(-50%);
        z-index: 2147483646; max-width: 1100px; padding: 12px 22px; border-radius: 10px;
        background: rgba(12,12,12,.88); color: #f4f4f4; font: 500 22px/1.35 Inter, system-ui, sans-serif;
        letter-spacing: -.01em; text-align: center; box-shadow: 0 10px 40px rgba(0,0,0,.45);
        border: 1px solid rgba(255,255,255,.08); opacity: 0; transition: opacity .35s ease; pointer-events: none; }
      #demo-caption.on { opacity: 1; }
      #demo-cursor { position: fixed; left: 0; top: 0; z-index: 2147483647; width: 26px; height: 26px;
        pointer-events: none; transition: transform .12s ease; }
      #demo-cursor.down { transform: scale(.82); }`;
    document.head.appendChild(style);
    const cap = document.createElement('div');
    cap.id = 'demo-caption';
    document.body.appendChild(cap);
    const cur = document.createElement('div');
    cur.id = 'demo-cursor';
    cur.innerHTML = '<svg viewBox="0 0 24 24" width="26" height="26"><path d="M4 2l15 11.5-6.6 1.2 3.9 7.3-2.7 1.4-3.9-7.4L4 21z" fill="#fff" stroke="#111" stroke-width="1.4" stroke-linejoin="round"/></svg>';
    document.body.appendChild(cur);
    const pos = window.__demoCursor ?? { x: 960, y: 540 };
    cur.style.translate = `${pos.x}px ${pos.y}px`;
    addEventListener('mousemove', (e) => {
      window.__demoCursor = { x: e.clientX, y: e.clientY };
      cur.style.translate = `${e.clientX}px ${e.clientY}px`;
    }, true);
    addEventListener('mousedown', () => cur.classList.add('down'), true);
    addEventListener('mouseup', () => cur.classList.remove('down'), true);
  };
  if (document.readyState === 'loading') addEventListener('DOMContentLoaded', install);
  else install();
};

const card = (title, lines) => `<!doctype html><html><head><style>
  html,body{margin:0;height:100%;background:#0f0f0f;color:#f2f2f2;font-family:Inter,system-ui,sans-serif}
  main{height:100%;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:28px}
  .mark{display:flex;align-items:center;gap:18px;font-size:64px;font-weight:600;letter-spacing:-.03em}
  .mark b{display:inline-flex;width:76px;height:76px;border-radius:16px;background:oklch(0.74 0.15 55);color:#111;align-items:center;justify-content:center;font-size:48px}
  .mark span{color:#9a9a9a;font-weight:500}
  h1{margin:0;font-size:40px;font-weight:500;letter-spacing:-.02em;max-width:1300px;text-align:center}
  p{margin:0;font-size:24px;color:#a3a3a3;text-align:center;max-width:1200px;line-height:1.5}
</style></head><body><main><div class="mark"><b>Y</b>yari<span>.run</span></div>
<h1>${title}</h1>${lines.map((l) => `<p>${l}</p>`).join('')}</main></body></html>`;

async function api(method, body, token) {
  const headers = { 'Content-Type': 'application/json' };
  if (token) headers.Authorization = `Bearer ${token}`;
  else headers['X-Yari-Dev-Subject'] = SUBJECT;
  const res = await fetch(`${API}/yari.v1.${method}`, { method: 'POST', headers, body: JSON.stringify(body) });
  const json = await res.json();
  if (!res.ok) throw new Error(`${method}: ${JSON.stringify(json)}`);
  return json;
}

(async () => {
  fs.mkdirSync(OUT, { recursive: true });
  const browser = await chromium.launch();
  const ctx = await browser.newContext({
    viewport: { width: W, height: H },
    recordVideo: { dir: OUT, size: { width: W, height: H } }
  });
  await ctx.addInitScript(overlay);
  const p = await ctx.newPage();
  const errors = [];
  p.on('pageerror', (e) => errors.push(String(e)));
  p.on('console', (m) => m.type() === 'error' && errors.push(m.text()));

  const pause = (ms) => p.waitForTimeout(ms);
  const caption = async (text, hold = 0) => {
    await p.evaluate((t) => {
      const el = document.getElementById('demo-caption');
      if (!el) return;
      el.textContent = t;
      el.classList.toggle('on', Boolean(t));
    }, text);
    if (hold) await pause(hold);
  };
  const moveTo = async (locator) => {
    await locator.scrollIntoViewIfNeeded();
    const box = await locator.boundingBox();
    if (!box) throw new Error('no box for ' + locator);
    await p.mouse.move(box.x + box.width / 2, box.y + box.height / 2, { steps: 28 });
    await pause(250);
  };
  const click = async (locator) => {
    await moveTo(locator);
    await locator.click();
    await pause(350);
  };
  const type = async (locator, text) => {
    await click(locator);
    await p.keyboard.type(text, { delay: 70 });
    await pause(300);
  };
  // Client-side navigation, like following a link in the app: no reload, captions stay up.
  const nav = async (url) => {
    await p.evaluate((u) => {
      const a = document.createElement('a');
      a.href = u;
      document.body.appendChild(a);
      a.click();
      a.remove();
    }, url);
    await p.waitForURL((u) => u.pathname === new URL(url).pathname).catch(() => {});
    await pause(400);
  };
  const key = async (combo, wait = 700) => {
    await p.keyboard.press(combo);
    await pause(wait);
  };

  // 1. Title card.
  await p.setContent(card('Deploy to the clouds you already use, from one workbench.', [
    'Progress demo, December 13, 2026. Recorded on the real app: real API, database and credential broker.'
  ]));
  await pause(4500);

  // 2. Create the organization through the product.
  await p.goto(APP + '/');
  await p.locator('#org-name').waitFor();
  await caption('Start with an organization. Everything below is created live, through the API.');
  await pause(1200);
  await type(p.locator('#org-name'), 'Kestrel Studio');
  await click(p.getByRole('button', { name: 'Create organization' }));
  await p.waitForURL(/\/o\//);
  const org = p.url().match(/\/o\/([^/]+)/)[1];
  await pause(1500);

  // 3. A project in a workspace. Production (protected) and Staging come with it.
  await caption('A project comes with a protected Production and a Staging environment.');
  await click(p.getByRole('button', { name: /New project/ }).first());
  await type(p.locator('#project-name'), 'mango-shop');
  if (!(await p.locator('#ws-name').count())) {
    await p.getByLabel(/Workspace/).selectOption({ label: 'New workspace' }).catch(() => {});
  }
  if (await p.locator('#ws-name').count()) {
    await p.locator('#ws-name').fill('');
    await type(p.locator('#ws-name'), 'Client work');
  }
  await click(p.getByRole('button', { name: 'Create project' }));
  await p.waitForURL(/\/e\//);
  await pause(2500);

  // 4. The workbench.
  await caption('The workbench: explorer on the left, editors as tabs, status bar below.', 3500);

  // 5. Sketch services on the canvas.
  await caption('Sketch services on the canvas. Ctrl K adds one from the providers you can use.');
  for (const [what, provider] of [[/Docker Image/, /Railway/], [/Database/, /Supabase/]]) {
    await key('Control+k', 900);
    await click(p.getByRole('option', { name: what }).first());
    await pause(500);
    await click(p.getByRole('option', { name: provider }).first());
    await pause(900);
    await key('Escape', 500);
  }
  await pause(1500);

  // 6. Plan review.
  await caption('Nothing changes until you review a plan: every change, its monthly cost and its risk.');
  await click(p.getByRole('button', { name: /^Deploy/ }).first());
  await pause(4500);
  await key('Escape', 800);

  // 7. Connections.
  await caption('Provider tokens go to the credential broker. They never come back to the browser.');
  await nav(`${APP}/o/${org}/connections`);
  await pause(2500);
  const connect = p.getByRole('button', { name: 'Connect', exact: true }).first();
  await click(connect);
  await pause(2500);
  await key('Escape', 900);

  // 8. A CI account asks to change Production: live notification, review, decision.
  const orgId = (await api('HierarchyService/ListOrganizations', {})).organizations.find((o) => o.slug === org).id;
  const bot = (await api('IdentityService/CreateServiceAccount', { organizationId: orgId, displayName: 'Release bot' })).principalId;
  await api('AccessService/GrantRole', { principalId: bot, role: 'ROLE_DEVELOPER', scope: { type: 'SCOPE_TYPE_ORGANIZATION', id: orgId } });
  const botToken = (await api('IdentityService/CreateApiToken', { organizationId: orgId, principalId: bot, label: 'release pipeline', ttlSeconds: 3600 })).token;
  const ws = (await api('HierarchyService/ListWorkspaces', { organizationId: orgId })).workspaces[0];
  const project = (await api('HierarchyService/ListProjects', { workspaceId: ws.id })).projects.find((x) => x.slug === 'mango-shop');
  const prod = (await api('HierarchyService/ListEnvironments', { projectId: project.id })).environments.find((e) => e.slug === 'production');
  await caption('Ctrl P jumps to any project, environment or page.');
  await key('Control+p', 700);
  await p.keyboard.type('production', { delay: 90 });
  await pause(1000);
  await key('Enter', 2500);
  await caption('Meanwhile, a CI account asks to change Production. Developers need an approval there.', 1500);
  const plan = (await api('PlanService/CreatePlan', { environmentId: prod.id, changes: [{ service: 'web', action: 'CHANGE_ACTION_CREATE', after: { name: 'web', kind: 'web', provider: 'railway' } }] }, botToken)).plan;
  await api('PlanService/ApplyPlan', { planId: plan.id }, botToken);
  const toast = p.getByRole('status').filter({ hasText: 'Approval requested' });
  await toast.waitFor({ timeout: 10000 });
  await caption('Approvers are told right away, in the app.', 3000);
  await click(toast.getByRole('link', { name: 'Review' }));
  await pause(1000);
  await caption('Review the exact diff, cost and risk. Approving starts the deploy; here we reject it.', 4500);
  await click(p.getByRole('button', { name: 'Reject' }));
  await pause(2000);

  // 9. Access and audit.
  await caption('Roles at every level, and who can touch each environment at a glance.');
  await nav(`${APP}/o/${org}/members`);
  await pause(4500);
  await caption('Everything lands in the audit log, with filters and CSV export.');
  await nav(`${APP}/o/${org}/audit`);
  await pause(4500);
  await caption('');

  // 10. Closing card.
  await p.setContent(card('Next: real deploys.', [
    'Railway, Vercel and Supabase adapters go live as soon as the test accounts are connected.',
    'Then the OpenCode agent, in its own sandbox, through the same plans and approvals.'
  ]));
  await pause(5000);

  const video = p.video();
  await ctx.close();
  await browser.close();
  const file = await video.path();
  fs.renameSync(file, path.join(OUT, 'progress.webm'));
  console.log('recorded', path.join(OUT, 'progress.webm'));
  if (errors.length) console.log('page errors:', JSON.stringify(errors.slice(0, 5)));
})();
