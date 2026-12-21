let THREE;

const $ = (s, root = document) => root.querySelector(s);
const $$ = (s, root = document) => Array.from(root.querySelectorAll(s));
const clamp = (v, a, b) => Math.min(b, Math.max(a, v));
const lerp = (a, b, t) => a + (b - a) * t;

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

$$('.service').forEach(card => {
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

const checkButton = $('#checkBtn');
const checkCard = $('.check-card');
function report(state, title, hint) {
  checkCard.dataset.state = state;
  $('#banner').className = 'banner ' + (state === 'error' ? 'bad' : state);
  $('#banner').textContent = title;
  $('#sthint').textContent = hint;
  checkButton.disabled = state === 'wait';
}

async function checkConn() {
  if (checkButton.disabled) return;
  report('wait', 'Проверяем DNS…', 'Ждём тестовый запрос с этого устройства.');
  const controller = new AbortController();
  const timeout = setTimeout(() => controller.abort(), 9000);
  try {
    const probe = randomHex(4);
    const options = { cache: 'no-store', signal: controller.signal };
    fetch('https://' + probe + '.dns.rudadns.online/', { ...options, mode: 'no-cors' }).catch(() => {});
    await new Promise(resolve => setTimeout(resolve, 1400));
    const res = await fetch('/api/check?probe=' + probe, options);
    if (!res.ok) throw new Error('DNS check failed');
    const result = await res.json();
    if (typeof result.dns !== 'boolean') throw new Error('Unexpected DNS response');
    if (result.dns) {
      report('ok', 'RUDA DNS подключён', 'Тестовый запрос прошёл через RUDA DNS.');
    } else {
      report('bad', 'Запрос не найден', 'Проверьте адрес DNS в настройках устройства или браузера и повторите проверку.');
    }
  } catch {
    report('error', 'Проверка недоступна', 'Не удалось получить ответ сервера. Попробуйте ещё раз позже.');
  } finally {
    clearTimeout(timeout);
    controller.abort();
  }
}
checkButton.addEventListener('click', checkConn);
const checkObserver = new IntersectionObserver(entries => {
  if (entries.some(entry => entry.isIntersecting)) {
    checkObserver.disconnect();
    if (checkCard.dataset.state === 'idle') checkConn();
  }
});
checkObserver.observe(checkCard);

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
let layout;
let spin = 0;
let paused = false;
let drag = null;
const planet = $('.planet');
const motion = $('#motion');

function turn(delta) {
  spin += delta;
  scenePulse = 0.6;
  if (paused) renderLoop();
}
function bindGlobe() {
  planet.classList.add('ready3d');
  $('.orbit-controls').hidden = false;
  canvas.tabIndex = 0;
  canvas.removeAttribute('aria-hidden');
  canvas.setAttribute('aria-label', 'Земля. Поворачивайте стрелками влево и вправо или перетаскиванием.');
  canvas.addEventListener('pointerdown', e => {
    if (!e.isPrimary || e.button !== 0) return;
    canvas.setPointerCapture(e.pointerId);
    drag = { id: e.pointerId, x: e.clientX };
  });
  canvas.addEventListener('pointermove', e => {
    if (drag?.id !== e.pointerId) return;
    turn((e.clientX - drag.x) * Math.PI / (2 * layout.earthR));
    drag.x = e.clientX;
  });
  canvas.addEventListener('lostpointercapture', () => { drag = null; });
  canvas.addEventListener('keydown', e => {
    if (!['ArrowLeft', 'ArrowRight'].includes(e.key)) return;
    e.preventDefault();
    turn(e.key === 'ArrowLeft' ? -0.4 : 0.4);
  });
  $('#west').onclick = () => turn(-0.4);
  $('#east').onclick = () => turn(0.4);
  let visible = true;
  const sync = () => {
    clock.getDelta();
    renderer.setAnimationLoop(!paused && visible && !document.hidden ? renderLoop : null);
  };
  motion.onclick = () => {
    paused = !paused;
    motion.textContent = paused ? 'Вращать' : 'Пауза';
    sync();
  };
  document.addEventListener('visibilitychange', sync);
  new IntersectionObserver(([entry]) => {
    visible = entry.isIntersecting;
    sync();
  }).observe(planet);
  new ResizeObserver(resizeScene).observe(planet);
}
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

function computeLayout() {
  const W = Math.max(1, planet.clientWidth);
  const H = Math.max(1, planet.clientHeight);
  const size = Math.min(W, H);
  const ppw = H / (2 * CAM_Z * Math.tan(FOV * DEG / 2));
  return { W, H, ppw, Rx: size * .415, Ry: size * .435,
    earthR: size * .308, iconPx: Math.min(54, size * .106) };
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
  resizeScene();
  initialized = true;
  bindGlobe();
  renderLoop();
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
  renderer.setSize(layout.W, layout.H, false);
  applyLayout();
  if (paused) renderLoop();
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
  const curScale = layout.earthR / layout.ppw;
  earthGroup.scale.setScalar(curScale);
  if (!paused && !drag) spin += dt * 0.055;
  earthMesh.rotation.y = a0 + spin;
  cloudMesh.rotation.y = a0 + spin + 0.012 * Math.sin(t * 0.03);

  scenePulse *= Math.exp(-dt * 2.8);
  const pulse = scenePulse;

  earthGlow.material.opacity = 0.24 + 0.035 * Math.sin(t * 0.5) + pulse * 0.06;

  updateNodes(t, pulse, 1, curScale);

  if (!reduceMotion) {
    stars.rotation.y += dt * 0.005;
    stars.rotation.x = Math.sin(t * 0.04) * 0.018;
  }

  sunTimer += dt;
  if (sunTimer > 30) {
    sunTimer = 0;
    updateSun();
  }

  renderer.render(scene, camera);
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
