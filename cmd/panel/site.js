let THREE;

const $ = (s, root = document) => root.querySelector(s);
const $$ = (s, root = document) => Array.from(root.querySelectorAll(s));
const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
const lerp = (a, b, t) => a + (b - a) * t;
const smooth = t => t * t * (3 - 2 * t);
const reduceMotion = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
const pointerFine = window.matchMedia('(pointer: fine)').matches;
let scenePulse = 0;

/* ---------- interactive light & tilt ---------- */
const spotlight = $('#spotlight');
if (spotlight && pointerFine && !reduceMotion) {
  let lit = false;
  window.addEventListener('pointermove', event => {
    if (!lit) { spotlight.classList.add('on'); lit = true; }
    spotlight.style.setProperty('--sx', event.clientX + 'px');
    spotlight.style.setProperty('--sy', event.clientY + 'px');
    const heroCopy = $('.hero-copy');
    if (heroCopy) {
      const mx = (event.clientX / window.innerWidth - 0.5) * 2;
      const my = (event.clientY / window.innerHeight - 0.5) * 2;
      heroCopy.style.setProperty('--mx', mx.toFixed(3));
      heroCopy.style.setProperty('--my', my.toFixed(3));
    }
    scenePulse = Math.max(scenePulse, 0.18);
  }, { passive: true });
}

$$('.bento-card').forEach(card => {
  if (!pointerFine || reduceMotion) return;
  card.addEventListener('pointermove', event => {
    const r = card.getBoundingClientRect();
    const x = (event.clientX - r.left) / r.width - 0.5;
    const y = (event.clientY - r.top) / r.height - 0.5;
    card.style.setProperty('--ry', (x * 7).toFixed(2) + 'deg');
    card.style.setProperty('--rx', (-y * 7).toFixed(2) + 'deg');
    scenePulse = Math.max(scenePulse, 0.22);
  }, { passive: true });
  card.addEventListener('pointerleave', () => {
    card.style.setProperty('--ry', '0deg');
    card.style.setProperty('--rx', '0deg');
  });
});

/* ---------- UI ---------- */
const header = $('#head');
const onScrollUI = () => header.classList.toggle('scrolled', window.scrollY > 18);
window.addEventListener('scroll', onScrollUI, { passive: true });
onScrollUI();

function randomHex(n) {
  const a = new Uint8Array(n);
  crypto.getRandomValues(a);
  return Array.from(a, b => b.toString(16).padStart(2, '0')).join('');
}

let checking = false;
async function checkConn() {
  if (checking) return;
  checking = true;
  const banner = $('#banner');
  const hint = $('#sthint');
  const btn = $('#checkBtn');
  banner.className = 'banner wait';
  banner.textContent = 'Проверяем подключение…';
  hint.textContent = 'Отправляем тестовый DNS-запрос. Это займёт около двух секунд.';
  btn.disabled = true;
  const probe = randomHex(4);
  try {
    fetch('https://' + probe + '.dns.rudadns.online/', { mode: 'no-cors', cache: 'no-store' }).catch(() => {});
  } catch (_) {}
  await new Promise(r => setTimeout(r, 1400));
  try {
    const res = await fetch('/api/check?probe=' + probe, { cache: 'no-store' });
    if (!res.ok) throw new Error('DNS check failed');
    const json = await res.json();
    if (json.dns) {
      banner.className = 'banner ok';
      banner.textContent = 'DNS настроен — запросы идут через RUDA DNS';
      hint.textContent = 'Тестовый запрос прошёл через RUDA DNS.';
    } else {
      banner.className = 'banner bad';
      banner.textContent = 'DNS пока не настроен';
      hint.textContent = 'Включите Частный DNS → dns.rudadns.online и повторите проверку.';
    }
  } catch (_) {
    banner.className = 'banner bad';
    banner.textContent = 'Не удалось проверить подключение';
    hint.textContent = 'Проверьте интернет и попробуйте ещё раз.';
  }
  btn.disabled = false;
  checking = false;
}
$('#checkBtn').addEventListener('click', checkConn);
setTimeout(checkConn, 900);

$$('.copy').forEach(button => {
  button.addEventListener('click', async () => {
    const value = button.dataset.copy;
    const old = button.textContent;
    try {
      await navigator.clipboard.writeText(value);
      button.textContent = 'Скопировано';
    } catch (_) {
      const ta = document.createElement('textarea');
      ta.value = value;
      ta.style.cssText = 'position:fixed;left:-9999px;top:0;opacity:0';
      document.body.appendChild(ta);
      ta.select();
      try { document.execCommand('copy'); button.textContent = 'Скопировано'; } catch (_) {}
      ta.remove();
    }
    setTimeout(() => { button.textContent = old; }, 1500);
  });
});

function selectTab(tab) {
  $$('.tab').forEach(t => {
    const on = t === tab;
    t.classList.toggle('active', on);
    t.setAttribute('aria-selected', on ? 'true' : 'false');
    t.tabIndex = on ? 0 : -1;
  });
  $$('.tabpane').forEach(p => p.classList.toggle('active', p.id === 'tab-' + tab.dataset.tab));
}
$$('.tab').forEach(tab => {
  tab.addEventListener('click', () => selectTab(tab));
  tab.addEventListener('keydown', event => {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight') return;
    event.preventDefault();
    const tabs = $$('.tab');
    const i = tabs.indexOf(tab);
    const next = tabs[(i + (event.key === 'ArrowRight' ? 1 : tabs.length - 1)) % tabs.length];
    selectTab(next);
    next.focus();
  });
});

document.documentElement.classList.add('js');
const reveal = new IntersectionObserver(entries => {
  entries.forEach(entry => {
    if (entry.isIntersecting) {
      entry.target.classList.add('in');
      scenePulse = Math.max(scenePulse, 0.55);
      reveal.unobserve(entry.target);
    }
  });
}, { threshold: 0.12, rootMargin: '0px 0px -8% 0px' });
$$('.reveal').forEach(el => reveal.observe(el));

/* ---------- 3D ---------- */
const canvas = $('#gl');
const FOV = 36;
const CAM_Z = 10;
const DEG = Math.PI / 180;
const TAU = Math.PI * 2;
const TILT_Z = -0.18;

const APPS = [
  { name: 'ChatGPT', src: '/logos/app-chatgpt.jpg', glow: '120,255,180', angle: Math.PI, phase: 0.2 },
  { name: 'Claude', src: '/logos/app-claude.jpg', glow: '255,150,100', angle: Math.PI * 2 / 3, phase: 1.4 },
  { name: 'Gemini', src: '/logos/app-gemini.jpg', glow: '110,170,255', angle: Math.PI * 4 / 3, phase: 2.5 },
  { name: 'Brawl Stars', src: '/logos/app-brawlstars.jpg', glow: '255,205,70', angle: 0, phase: 3.5 },
  { name: 'Clash Royale', src: '/logos/app-clashroyale.jpg', glow: '90,170,255', angle: Math.PI / 3, phase: 4.4 },
  { name: 'Clash of Clans', src: '/logos/app-clashofclans.jpg', glow: '255,155,70', angle: Math.PI * 5 / 3, phase: 5.4 }
];

let renderer = null;
let scene, camera, world, earthGroup, earthMesh, cloudMesh, atmoMesh, earthGlow;
let earthMat, cloudMat, atmoMat;
let nodesGroup, orbitLine, lineMesh, lineGeo;
let stars, clock;
let nodes = [];
let packetSprites = [];
let initialized = false;
let firstFrame = true;
let layout = null;
let curX = 0;
let curY = 0;
let curScale = 0.01;
let curNodeOpacity = 1;
let spin = 0;
let sunTimer = 0;
let sunWorld;
let userLonRad = 0;
let a0 = -Math.PI / 2;

const radialCache = new Map();
function radialTexture(rgb, stops = [[0, 1], [0.16, 0.55], [0.44, 0.17], [1, 0]]) {
  if (radialCache.has(rgb)) return radialCache.get(rgb);
  const c = document.createElement('canvas');
  c.width = c.height = 256;
  const ctx = c.getContext('2d');
  const g = ctx.createRadialGradient(128, 128, 0, 128, 128, 128);
  stops.forEach(([at, alpha]) => g.addColorStop(at, `rgba(${rgb},${alpha})`));
  ctx.fillStyle = g;
  ctx.fillRect(0, 0, 256, 256);
  const tex = new THREE.CanvasTexture(c);
  tex.colorSpace = THREE.SRGBColorSpace;
  radialCache.set(rgb, tex);
  return tex;
}

function roundRect(ctx, x, y, w, h, r) {
  const rr = Math.min(r, w / 2, h / 2);
  ctx.beginPath();
  ctx.moveTo(x + rr, y);
  ctx.arcTo(x + w, y, x + w, y + h, rr);
  ctx.arcTo(x + w, y + h, x, y + h, rr);
  ctx.arcTo(x, y + h, x, y, rr);
  ctx.arcTo(x, y, x + w, y, rr);
  ctx.closePath();
}

function makeNodeTexture(image) {
  const c = document.createElement('canvas');
  c.width = c.height = 256;
  const ctx = c.getContext('2d');
  const x = 10, y = 10, w = 236, h = 236, r = 54;
  ctx.clearRect(0, 0, 256, 256);
  ctx.save();
  roundRect(ctx, x, y, w, h, r);
  ctx.clip();
  ctx.drawImage(image, x, y, w, h);
  ctx.restore();
  ctx.lineWidth = 3;
  ctx.strokeStyle = 'rgba(255,255,255,.36)';
  roundRect(ctx, x + 1.5, y + 1.5, w - 3, h - 3, r - 1.5);
  ctx.stroke();
  const tex = new THREE.CanvasTexture(c);
  tex.colorSpace = THREE.SRGBColorSpace;
  tex.anisotropy = 4;
  return tex;
}

function loadImage(src) {
  return new Promise((resolve, reject) => {
    const img = new Image();
    img.decoding = 'async';
    img.onload = () => resolve(img);
    img.onerror = reject;
    img.src = src;
  });
}

function userLongitude() {
  const offsetMinutes = new Date().getTimezoneOffset();
  return clamp(-offsetMinutes / 4, -170, 170);
}

function rotateY(x, y, z, a) {
  const c = Math.cos(a), s = Math.sin(a);
  return [x * c + z * s, y, -x * s + z * c];
}
function rotateZ(x, y, z, a) {
  const c = Math.cos(a), s = Math.sin(a);
  return [x * c - y * s, x * s + y * c, z];
}

function updateSun() {
  const now = new Date();
  const start = Date.UTC(now.getUTCFullYear(), 0, 0);
  const dayOfYear = Math.floor((now.getTime() - start) / 86400000);
  const utcHours = now.getUTCHours() + now.getUTCMinutes() / 60 + now.getUTCSeconds() / 3600;
  const decl = (-23.44 * Math.cos(TAU * (dayOfYear + 10) / 365.25)) * DEG;
  const subLon = ((12 - utcHours) * 15) * DEG;
  const lx = Math.cos(decl) * Math.cos(subLon);
  const ly = Math.sin(decl);
  const lz = -Math.cos(decl) * Math.sin(subLon);
  let v = rotateY(lx, ly, lz, a0);
  v = rotateZ(v[0], v[1], v[2], TILT_Z);
  sunWorld.set(v[0], v[1], v[2]).normalize();
  if (earthMat) earthMat.uniforms.uSunDir.value.copy(sunWorld);
  if (cloudMat) cloudMat.uniforms.uSunDir.value.copy(sunWorld);
  if (atmoMat) atmoMat.uniforms.uSunDir.value.copy(sunWorld);
}

function ellipseRadius(rx, ry, angle) {
  const cx = Math.cos(angle), sy = Math.sin(angle);
  return 1 / Math.sqrt((cx / rx) * (cx / rx) + (sy / ry) * (sy / ry));
}

function computeLayout() {
  const W = window.innerWidth;
  const H = window.innerHeight;
  const sy = window.scrollY;
  const ppw = H / (2 * CAM_Z * Math.tan(FOV * DEG / 2));
  const wide = W > 740;

  if (wide) {
    const side = $('.hero-side').getBoundingClientRect();
    const grid = $('.hero-grid').getBoundingClientRect();
    const top = Math.min(side.top, grid.top) + sy;
    const bottom = Math.max(side.bottom, grid.bottom) + sy;
    const left = side.left;
    const right = Math.max(side.right, grid.right);
    const cx = (left + right) / 2;
    const cy = (top + bottom) / 2;
    const halfW = Math.max(90, (right - left) / 2 - 2);
    const halfH = Math.max(150, (bottom - top) / 2 - 2);
    const iconPx = clamp(44, W * 0.04, 58);
    const Rx = Math.max(72, halfW - iconPx / 2 - 8);
    const RyMax = (halfH - iconPx / 2 - 8) / 0.866;
    const Ry = Math.max(56, Math.min(Rx * 1.2, RyMax));
    const diag = ellipseRadius(Rx, Ry, Math.PI / 3);
    const R = Math.max(52, Math.min(Rx - iconPx / 2 - 12, diag - iconPx / 2 - 14));
    return { mode: 'wide', W, H, ppw, cx, cy, Rx, Ry, earthR: R, iconPx };
  }

  const grid = $('.hero-grid').getBoundingClientRect();
  const actions = $('.hero-actions').getBoundingClientRect();
  const actionsBottom = actions.bottom + sy;
  const dock = $('.dock');
  const dockVisible = dock && getComputedStyle(dock).display !== 'none';
  const drect = dock ? dock.getBoundingClientRect() : null;
  const bottomLimit = dockVisible ? drect.top - 8 : H - 28;
  let top = actionsBottom + 10;
  let areaH = bottomLimit - top;
  if (areaH < 140) {
    areaH = Math.max(140, H - 44 - top);
  }
  const cx = grid.left + grid.width / 2;
  const cy = top + areaH / 2;
  const halfW = Math.max(120, grid.width / 2 - 2);
  const iconPx = clamp(36, W * 0.105, 48);
  const Rx = Math.max(80, halfW - iconPx / 2 - 6);
  const RyMax = (areaH / 2 - iconPx / 2 - 4) / 0.866;
  const Ry = Math.max(46, Math.min(Rx * 0.7, RyMax));
  const diag = ellipseRadius(Rx, Ry, Math.PI / 3);
  const R = Math.max(46, Math.min(Rx - iconPx / 2 - 12, diag - iconPx / 2 - 12, 150, areaH * 0.4));
  return { mode: 'compact', W, H, ppw, cx, cy, Rx, Ry, earthR: R, iconPx };
}

function createScene(assets) {
  scene = new THREE.Scene();
  camera = new THREE.PerspectiveCamera(FOV, window.innerWidth / window.innerHeight, 0.1, 160);
  camera.position.set(0, 0, CAM_Z);

  world = new THREE.Group();
  scene.add(world);

  earthGroup = new THREE.Group();
  earthGroup.rotation.z = TILT_Z;
  world.add(earthGroup);

  const maxAniso = Math.min(8, renderer.capabilities.getMaxAnisotropy());
  [assets.day, assets.night, assets.spec, assets.clouds].forEach(tex => { tex.anisotropy = maxAniso; });

  earthMat = new THREE.ShaderMaterial({
    uniforms: {
      uDay: { value: assets.day },
      uNight: { value: assets.night },
      uSpec: { value: assets.spec },
      uSunDir: { value: sunWorld.clone() }
    },
    vertexShader: `
      varying vec2 vUv;
      varying vec3 vN;
      varying vec3 vW;
      void main() {
        vUv = uv;
        vec4 wp = modelMatrix * vec4(position, 1.0);
        vW = wp.xyz;
        vN = normalize(mat3(modelMatrix) * normal);
        gl_Position = projectionMatrix * viewMatrix * wp;
      }
    `,
    fragmentShader: `
      uniform sampler2D uDay;
      uniform sampler2D uNight;
      uniform sampler2D uSpec;
      uniform vec3 uSunDir;
      varying vec2 vUv;
      varying vec3 vN;
      varying vec3 vW;
      void main() {
        vec3 N = normalize(vN);
        vec3 V = normalize(cameraPosition - vW);
        vec3 L = normalize(uSunDir);
        float sd = dot(N, L);
        float day = smoothstep(-0.18, 0.2, sd);
        float direct = max(sd, 0.0);
        vec3 dayCol = texture2D(uDay, vUv).rgb;
        vec3 nightCol = texture2D(uNight, vUv).rgb;
        vec3 col = dayCol * (0.09 + 1.12 * direct);
        vec3 city = nightCol * vec3(1.45, 1.18, 0.82) * 2.3 + vec3(0.002, 0.004, 0.009);
        col = mix(city, col, day);
        vec3 H = normalize(L + V);
        float spec = pow(max(dot(N, H), 0.0), 76.0) * texture2D(uSpec, vUv).r * day;
        col += vec3(0.55, 0.72, 0.96) * spec * 0.85;
        float rim = pow(1.0 - clamp(dot(N, V), 0.0, 1.0), 3.0);
        col += vec3(0.16, 0.4, 0.85) * rim * (0.12 + 0.48 * day);
        gl_FragColor = vec4(col, 1.0);
        #include <tonemapping_fragment>
        #include <colorspace_fragment>
      }
    `
  });
  earthMesh = new THREE.Mesh(new THREE.SphereGeometry(1, 96, 64), earthMat);
  earthGroup.add(earthMesh);

  cloudMat = new THREE.ShaderMaterial({
    uniforms: {
      uClouds: { value: assets.clouds },
      uSunDir: { value: sunWorld.clone() }
    },
    transparent: true,
    depthWrite: false,
    vertexShader: `
      varying vec2 vUv;
      varying vec3 vN;
      void main() {
        vUv = uv;
        vN = normalize(mat3(modelMatrix) * normal);
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      uniform sampler2D uClouds;
      uniform vec3 uSunDir;
      varying vec2 vUv;
      varying vec3 vN;
      void main() {
        float sd = dot(normalize(vN), normalize(uSunDir));
        float day = smoothstep(-0.28, 0.24, sd);
        vec3 c = vec3(0.92, 0.96, 1.0) * (0.08 + 0.92 * max(sd, 0.0));
        float a = texture2D(uClouds, vUv).a;
        gl_FragColor = vec4(c, a * (0.42 + 0.6 * day));
        #include <tonemapping_fragment>
        #include <colorspace_fragment>
      }
    `
  });
  cloudMesh = new THREE.Mesh(new THREE.SphereGeometry(1.012, 80, 52), cloudMat);
  cloudMesh.renderOrder = 1;
  earthGroup.add(cloudMesh);

  atmoMat = new THREE.ShaderMaterial({
    uniforms: {
      uColor: { value: new THREE.Color(0x4f9fff) },
      uSunDir: { value: sunWorld.clone() }
    },
    transparent: true,
    depthWrite: false,
    blending: THREE.AdditiveBlending,
    side: THREE.BackSide,
    vertexShader: `
      varying vec3 vNView;
      varying vec3 vNWorld;
      void main() {
        vNView = normalize(normalMatrix * normal);
        vNWorld = normalize(mat3(modelMatrix) * normal);
        gl_Position = projectionMatrix * modelViewMatrix * vec4(position, 1.0);
      }
    `,
    fragmentShader: `
      uniform vec3 uColor;
      uniform vec3 uSunDir;
      varying vec3 vNView;
      varying vec3 vNWorld;
      void main() {
        float intensity = pow(max(0.62 - dot(vNView, vec3(0.0, 0.0, 1.0)), 0.0), 3.2);
        float lit = smoothstep(-0.55, 0.35, dot(normalize(vNWorld), normalize(uSunDir)));
        vec3 c = mix(vec3(0.04, 0.1, 0.3), uColor, lit);
        gl_FragColor = vec4(c, clamp(intensity * 1.12, 0.0, 0.9));
      }
    `
  });
  atmoMesh = new THREE.Mesh(new THREE.SphereGeometry(1.09, 72, 48), atmoMat);
  atmoMesh.renderOrder = 2;
  earthGroup.add(atmoMesh);

  earthGlow = new THREE.Sprite(new THREE.SpriteMaterial({
    map: radialTexture('48,120,255'),
    transparent: true,
    opacity: 0.26,
    blending: THREE.AdditiveBlending,
    depthWrite: false
  }));
  earthGlow.position.z = -0.35;
  earthGlow.scale.set(3.7, 3.7, 1);
  earthGroup.add(earthGlow);

  earthMesh.rotation.y = a0;
  cloudMesh.rotation.y = a0 + 0.025;

  nodesGroup = new THREE.Group();
  scene.add(nodesGroup);

  orbitLine = new THREE.LineLoop(
    new THREE.BufferGeometry(),
    new THREE.LineBasicMaterial({
      color: 0x83ffad,
      transparent: true,
      opacity: 0.16,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    })
  );
  nodesGroup.add(orbitLine);

  lineGeo = new THREE.BufferGeometry();
  lineGeo.setAttribute('position', new THREE.BufferAttribute(new Float32Array(APPS.length * 2 * 3), 3));
  lineMesh = new THREE.LineSegments(lineGeo, new THREE.LineBasicMaterial({
    color: 0x8fffb6,
    transparent: true,
    opacity: 0.14,
    blending: THREE.AdditiveBlending,
    depthWrite: false
  }));
  nodesGroup.add(lineMesh);

  APPS.forEach((def, index) => {
    const group = new THREE.Group();
    nodesGroup.add(group);

    const glow = new THREE.Sprite(new THREE.SpriteMaterial({
      map: radialTexture(def.glow),
      transparent: true,
      opacity: 0.34,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    }));
    group.add(glow);

    const tile = new THREE.Sprite(new THREE.SpriteMaterial({
      map: makeNodeTexture(assets.apps[index]),
      transparent: true,
      depthWrite: false
    }));
    group.add(tile);

    const packet = new THREE.Sprite(new THREE.SpriteMaterial({
      map: radialTexture(def.glow),
      transparent: true,
      opacity: 0.85,
      blending: THREE.AdditiveBlending,
      depthWrite: false
    }));
    nodesGroup.add(packet);
    packetSprites.push(packet);

    nodes.push({ def, group, glow, tile, baseX: 1, baseY: 0, startX: 1, startY: 0, iconN: 0.4 });
  });

  const starCount = window.innerWidth < 740 ? 900 : 2100;
  const starPos = new Float32Array(starCount * 3);
  const starCol = new Float32Array(starCount * 3);
  for (let i = 0; i < starCount; i++) {
    const r = 28 + Math.random() * 34;
    const theta = Math.random() * TAU;
    const phi = Math.acos(2 * Math.random() - 1);
    starPos[i * 3] = Math.sin(phi) * Math.cos(theta) * r;
    starPos[i * 3 + 1] = Math.cos(phi) * r;
    starPos[i * 3 + 2] = Math.sin(phi) * Math.sin(theta) * r;
    const tone = Math.random();
    const warm = tone > 0.93;
    const blue = tone < 0.22;
    starCol[i * 3] = warm ? 1 : blue ? 0.58 : 0.82;
    starCol[i * 3 + 1] = warm ? 0.62 : blue ? 0.78 : 0.88;
    starCol[i * 3 + 2] = warm ? 0.25 : blue ? 1 : 0.94;
  }
  const starGeo = new THREE.BufferGeometry();
  starGeo.setAttribute('position', new THREE.BufferAttribute(starPos, 3));
  starGeo.setAttribute('color', new THREE.BufferAttribute(starCol, 3));
  stars = new THREE.Points(starGeo, new THREE.PointsMaterial({
    size: 0.115,
    map: radialTexture('255,255,255'),
    alphaTest: 0.015,
    vertexColors: true,
    transparent: true,
    opacity: 0.7,
    blending: THREE.AdditiveBlending,
    depthWrite: false,
    sizeAttenuation: true
  }));
  scene.add(stars);

  updateSun();
  applyLayout();

  clock = new THREE.Clock();
  firstFrame = true;
  initialized = true;
  renderer.setAnimationLoop(renderLoop);
}

function applyLayout() {
  layout = computeLayout();
  if (!earthGroup || !camera) return;
  camera.aspect = layout.W / layout.H;
  camera.updateProjectionMatrix();

  const rxN = layout.Rx / layout.earthR;
  const ryN = layout.Ry / layout.earthR;
  const iconN = layout.iconPx / layout.earthR;

  const pts = [];
  for (let i = 0; i <= 220; i++) {
    const a = (i / 220) * TAU;
    pts.push(new THREE.Vector3(Math.cos(a) * rxN, Math.sin(a) * ryN, 0.005));
  }
  orbitLine.geometry.dispose();
  orbitLine.geometry = new THREE.BufferGeometry().setFromPoints(pts);

  nodes.forEach(node => {
    const a = node.def.angle;
    node.baseX = Math.cos(a) * rxN;
    node.baseY = Math.sin(a) * ryN;
    const len = Math.max(0.001, Math.hypot(node.baseX, node.baseY));
    node.startX = (node.baseX / len) * 1.075;
    node.startY = (node.baseY / len) * 1.075;
    node.iconN = iconN;
    node.tile.scale.set(iconN, iconN, 1);
    node.glow.scale.set(iconN * 1.85, iconN * 1.85, 1);
    node.group.position.set(node.baseX, node.baseY, 0.09);
  });
}

function resizeScene() {
  if (!renderer) return;
  layout = computeLayout();
  camera.aspect = layout.W / layout.H;
  camera.updateProjectionMatrix();
  const ratio = Math.min(window.devicePixelRatio || 1, layout.W < 740 ? 1.5 : 2);
  renderer.setPixelRatio(ratio);
  renderer.setSize(layout.W, layout.H);
  applyLayout();
}

function updateNodes(t, pulse, fade, scale) {
  nodesGroup.position.copy(world.position);
  nodesGroup.scale.setScalar(scale);
  const visible = fade > 0.012;
  nodesGroup.visible = visible;
  if (!visible) return;

  const arr = lineGeo.attributes.position.array;
  nodes.forEach((node, i) => {
    const bobX = Math.sin(t * 0.72 + node.def.phase) * 0.014;
    const bobY = Math.cos(t * 0.58 + node.def.phase * 1.3) * 0.016;
    const nx = node.baseX + bobX;
    const ny = node.baseY + bobY;

    node.group.position.set(nx, ny, 0.09);
    node.tile.material.opacity = fade;
    node.glow.material.opacity = (0.34 + Math.sin(t * 1.7 + node.def.phase) * 0.07 + pulse * 0.16) * fade;

    arr[i * 6] = node.startX;
    arr[i * 6 + 1] = node.startY;
    arr[i * 6 + 2] = 0.018;
    arr[i * 6 + 3] = nx;
    arr[i * 6 + 4] = ny;
    arr[i * 6 + 5] = 0.018;

    const packet = packetSprites[i];
    const k = (t * 0.27 + node.def.phase * 0.19) % 1;
    const s = Math.sin(Math.PI * k);
    packet.position.set(
      lerp(node.startX, nx, k),
      lerp(node.startY, ny, k),
      0.065
    );
    packet.material.opacity = s * 0.85 * fade;
    const ps = node.iconN * (0.16 + 0.28 * s);
    packet.scale.set(ps, ps, 1);
  });
  lineGeo.attributes.position.needsUpdate = true;
  lineMesh.material.opacity = (0.12 + pulse * 0.2) * fade;
  orbitLine.material.opacity = (0.15 + pulse * 0.08) * fade;
}

function renderLoop() {
  if (!initialized) return;
  const dt = Math.min(clock.getDelta(), 0.05);
  const t = clock.elapsedTime;
  const W = window.innerWidth;
  const H = window.innerHeight;

  const card = $('.b-free');
  let influence = 0;
  let cardCx = layout.cx;
  let cardCy = layout.cy;
  let cardR = layout.earthR;
  let alpha = 1;

  if (card) {
    const cr = card.getBoundingClientRect();
    cardCx = cr.left + cr.width / 2;
    cardCy = cr.top + cr.height / 2;
    const dist = Math.abs(cardCy - H * 0.48);
    const raw = clamp(1 - (dist - H * 0.1) / (H * 0.64), 0, 1);
    influence = smooth(raw);
    const fit = Math.min(cr.width, cr.height) * 0.46;
    cardR = clamp(fit, layout.earthR * 0.9, layout.earthR * 1.85);
    alpha = clamp((cardCy + H * 0.08) / (H * 0.28), 0, 1);
  }

  const targetX = layout.cx + (cardCx - layout.cx) * influence;
  const targetY = layout.cy + (cardCy - layout.cy) * influence;
  const targetR = layout.earthR + (cardR - layout.earthR) * influence;
  const tx = (targetX - W / 2) / layout.ppw;
  const ty = (H / 2 - targetY) / layout.ppw;
  const ts = targetR / layout.ppw;

  const first = firstFrame;
  if (first) {
    curX = tx;
    curY = ty;
    curScale = ts;
    firstFrame = false;
  }
  const k = 1 - Math.exp(-dt * 7.5);
  curX = lerp(curX, tx, k);
  curY = lerp(curY, ty, k);
  curScale = lerp(curScale, ts, k);

  world.position.set(curX, curY, 0);
  earthGroup.scale.setScalar(curScale);

  if (!reduceMotion) spin += dt * 0.031;
  earthMesh.rotation.y = a0 + spin;
  cloudMesh.rotation.y = a0 + spin * 1.025 + 0.012 * Math.sin(t * 0.03);

  scenePulse *= Math.exp(-dt * 2.8);
  const pulse = scenePulse;

  earthGlow.material.opacity = 0.24 + 0.035 * Math.sin(t * 0.5) + pulse * 0.06;

  const heroPresence = clamp(1 - (window.scrollY - H * 0.5) / (H * 0.24), 0, 1);
  const leave = 1 - smooth(clamp((influence - 0.04) / 0.3, 0, 1));
  const nodesAllowed = window.scrollY < H * 0.68 && influence < 0.42;
  const targetNodes = nodesAllowed ? heroPresence * leave : 0;
  if (first || !nodesAllowed) curNodeOpacity = targetNodes;
  curNodeOpacity = lerp(curNodeOpacity, targetNodes, 1 - Math.exp(-dt * 8));
  updateNodes(reduceMotion ? t * 0.25 : t, pulse, curNodeOpacity, curScale);

  if (!reduceMotion) {
    stars.rotation.y += dt * 0.005;
    stars.rotation.x = Math.sin(t * 0.04) * 0.018;
  }

  sunTimer += dt;
  if (sunTimer > 30) {
    sunTimer = 0;
    updateSun();
  }

  const a = alpha.toFixed(3);
  if (canvas.style.opacity !== a) canvas.style.opacity = a;
  if (alpha > 0.004) renderer.render(scene, camera);
}

function fail3D(error) {
  document.documentElement.classList.add('no-webgl');
  console.warn('WebGL disabled:', error);
}

function boot3D() {
  userLonRad = userLongitude() * DEG;
  a0 = -Math.PI / 2 - userLonRad;

  try {
    renderer = new THREE.WebGLRenderer({
      canvas,
      antialias: window.innerWidth >= 740,
      alpha: true,
      powerPreference: 'high-performance'
    });
    renderer.setClearColor(0x000000, 0);
    renderer.outputColorSpace = THREE.SRGBColorSpace;
    renderer.toneMapping = THREE.ACESFilmicToneMapping;
    renderer.toneMappingExposure = 1.08;
    renderer.setPixelRatio(Math.min(window.devicePixelRatio || 1, window.innerWidth < 740 ? 1.5 : 2));
    renderer.setSize(window.innerWidth, window.innerHeight);

    const loader = new THREE.TextureLoader();
    const loadTex = (url, colorSpace = THREE.SRGBColorSpace) => new Promise((resolve, reject) => {
      loader.load(url, tex => {
        tex.colorSpace = colorSpace;
        resolve(tex);
      }, undefined, reject);
    });

    Promise.all([
      loadTex('/space/earth_day.jpg'),
      loadTex('/space/earth_night.png'),
      loadTex('/space/earth_spec.jpg', THREE.NoColorSpace),
      loadTex('/space/earth_clouds.png'),
      ...APPS.map(def => loadImage(def.src))
    ]).then(results => {
      const [day, night, spec, clouds, ...appImages] = results;
      createScene({ day, night, spec, clouds, apps: appImages });
      window.addEventListener('resize', resizeScene, { passive: true });
      document.addEventListener('visibilitychange', () => {
        if (!initialized) return;
        if (document.hidden) {
          renderer.setAnimationLoop(null);
        } else {
          clock.getDelta();
          updateSun();
          renderer.setAnimationLoop(renderLoop);
        }
      });
    }).catch(fail3D);
  } catch (error) {
    fail3D(error);
  }
}

if (reduceMotion || navigator.connection?.saveData) {
  document.documentElement.classList.add('no-webgl');
} else {
  import('./three.module.js').then(module => {
    THREE = module;
    sunWorld = new THREE.Vector3(1, 0, 0);
    boot3D();
  }).catch(fail3D);
}
