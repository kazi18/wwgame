// minigame/game.js：微信小游戏平台层（spec 2.9）。只做：加载 wasm、显示帧缓冲、转发触摸、读写存档。
// 不画任何东西（画面外只用 #1b1420 清屏）；不引入 npm 包、适配器或 wasm_exec.js。≤ 300 行（B-7）。
'use strict';

var WASM_PATH = 'wwgame.wasm.br';
var SAVE_KEY = 'wwgame_save';
var FB_W = 480;
var FB_H = 270;
var CLEAR = [0x1b / 255, 0x14 / 255, 0x20 / 255];
var EBADF = 8;
var ENOSYS = 52;
var TWO32 = 4294967296;

var ex = null; // wasm 导出
var fbPtr = 0;
var lastT = 0;

function mem() { return ex.memory.buffer; } // 内存会增长，每次都重新取（2.9）
function dv() { return new DataView(mem()); }
function u8(ptr, len) { return new Uint8Array(mem(), ptr, len); }

// ---------------------------------------------------------------- WASI 桩函数（与 minigame/wasi_imports.txt 一一对应）

function writeZeros2(a, b) { var d = dv(); d.setUint32(a, 0, true); d.setUint32(b, 0, true); return 0; }

var wasi = {
  args_get: function () { return 0; },
  args_sizes_get: function (argc, size) { return writeZeros2(argc, size); },
  environ_get: function () { return 0; },
  environ_sizes_get: function (cnt, size) { return writeZeros2(cnt, size); },
  clock_time_get: function (id, precision, out) {
    // 纳秒 = 毫秒 × 1e6，拆成两次 32 位写入，不用 BigInt（precision 是 i64，忽略）
    var ms = Date.now();
    var msHi = Math.floor(ms / TWO32);
    var lo = (ms - msHi * TWO32) * 1e6;
    var carry = Math.floor(lo / TWO32);
    var d = dv();
    d.setUint32(out, lo - carry * TWO32, true);
    d.setUint32(out + 4, msHi * 1e6 + carry, true);
    return 0;
  },
  fd_write: function (fd, iovs, iovsLen, nwritten) {
    var d = dv();
    var s = '';
    var total = 0;
    for (var i = 0; i < iovsLen; i++) {
      var p = d.getUint32(iovs + i * 8, true);
      var n = d.getUint32(iovs + i * 8 + 4, true);
      s += bytesToString(u8(p, n));
      total += n;
    }
    console.log(s);
    d.setUint32(nwritten, total, true);
    return 0;
  },
  fd_read: function () { return ENOSYS; },
  fd_close: function () { return 0; },
  fd_fdstat_get: function () { return 0; },
  fd_fdstat_set_flags: function () { return 0; },
  // Go 运行时在初始化时从 fd 3 起枚举预打开目录，直到 EBADF 为止（ASSUMPTIONS A51）
  fd_prestat_get: function () { return EBADF; },
  fd_prestat_dir_name: function () { return ENOSYS; },
  poll_oneoff: function () { return 0; },
  sched_yield: function () { return 0; },
  random_get: function (buf, len) {
    var b = u8(buf, len);
    for (var i = 0; i < len; i++) b[i] = (Math.random() * 256) | 0;
    return 0;
  },
  proc_exit: function (code) { throw new Error('wasm proc_exit ' + code); }
};

function bytesToString(b) {
  var s = '';
  var CHUNK = 8192;
  for (var i = 0; i < b.length; i += CHUNK) {
    s += String.fromCharCode.apply(null, b.subarray(i, Math.min(i + CHUNK, b.length)));
  }
  return s;
}

// ---------------------------------------------------------------- 画布与 WebGL 1

var info = wx.getWindowInfo ? wx.getWindowInfo() : wx.getSystemInfoSync();
var dpr = info.pixelRatio || 1;
var canvas = wx.createCanvas();
canvas.width = Math.round(info.windowWidth * dpr);
canvas.height = Math.round(info.windowHeight * dpr);
var gl = canvas.getContext('webgl', { antialias: false, alpha: false, depth: false, stencil: false });
var tex = null;

var VS = 'attribute vec2 p;varying vec2 uv;' +
  'void main(){uv=vec2(p.x*0.5+0.5,0.5-p.y*0.5);gl_Position=vec4(p,0.0,1.0);}';
// 片元着色器优先 highp：mediump 在 480 个纹素宽时可能在右边缘采到相邻纹素
var FS = '#ifdef GL_FRAGMENT_PRECISION_HIGH\nprecision highp float;\n#else\nprecision mediump float;\n#endif\n' +
  'varying vec2 uv;uniform sampler2D t;void main(){gl_FragColor=texture2D(t,uv);}';

function shader(type, src) {
  var s = gl.createShader(type);
  gl.shaderSource(s, src);
  gl.compileShader(s);
  if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s));
  return s;
}

function setupGL() {
  var prog = gl.createProgram();
  gl.attachShader(prog, shader(gl.VERTEX_SHADER, VS));
  gl.attachShader(prog, shader(gl.FRAGMENT_SHADER, FS));
  gl.linkProgram(prog);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(prog));
  gl.useProgram(prog);

  var buf = gl.createBuffer();
  gl.bindBuffer(gl.ARRAY_BUFFER, buf);
  gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, 1, 1]), gl.STATIC_DRAW);
  var loc = gl.getAttribLocation(prog, 'p');
  gl.enableVertexAttribArray(loc);
  gl.vertexAttribPointer(loc, 2, gl.FLOAT, false, 0, 0);

  tex = gl.createTexture();
  gl.bindTexture(gl.TEXTURE_2D, tex);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.NEAREST);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.NEAREST);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  gl.pixelStorei(gl.UNPACK_ALIGNMENT, 1);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, FB_W, FB_H, 0, gl.RGBA, gl.UNSIGNED_BYTE, null);
  gl.uniform1i(gl.getUniformLocation(prog, 't'), 0);
}

function present() {
  gl.viewport(0, 0, canvas.width, canvas.height);
  gl.clearColor(CLEAR[0], CLEAR[1], CLEAR[2], 1);
  gl.clear(gl.COLOR_BUFFER_BIT);
  gl.texSubImage2D(gl.TEXTURE_2D, 0, 0, 0, FB_W, FB_H, gl.RGBA, gl.UNSIGNED_BYTE, u8(fbPtr, FB_W * FB_H * 4));
  var x = ex.ww_blit_x();
  var y = ex.ww_blit_y();
  var w = ex.ww_blit_w();
  var h = ex.ww_blit_h();
  gl.viewport(x, canvas.height - y - h, w, h); // WebGL 的 y 轴向上
  gl.drawArrays(gl.TRIANGLE_STRIP, 0, 4);
}

// ---------------------------------------------------------------- 视口、输入、存档

function setViewport() {
  var sa = info.safeArea || { left: 0, top: 0, width: info.windowWidth, height: info.windowHeight };
  ex.ww_set_viewport(canvas.width, canvas.height,
    Math.round(sa.left * dpr), Math.round(sa.top * dpr),
    Math.floor(sa.width * dpr), Math.floor(sa.height * dpr));
}

function touchHandler(kind) {
  return function (e) {
    var t = (e.touches && e.touches[0]) || (e.changedTouches && e.changedTouches[0]);
    if (!t || !ex) return;
    ex.ww_pointer(kind, Math.floor(t.clientX * dpr), Math.floor(t.clientY * dpr));
  };
}

function saveNow() {
  var ptr = ex.ww_save_ptr();
  var len = ex.ww_save_len();
  try {
    wx.setStorageSync(SAVE_KEY, bytesToString(u8(ptr, len)));
    ex.ww_save_ack();
  } catch (err) {
    console.error('save failed', err);
  }
}

function loadSave() {
  var s = '';
  try { s = wx.getStorageSync(SAVE_KEY) || ''; } catch (err) { s = ''; }
  if (typeof s !== 'string' || s.length === 0) return ex.ww_init(0, 0);
  var n = s.length;
  var ptr = ex.ww_alloc(n);
  var b = u8(ptr, n);
  for (var i = 0; i < n; i++) b[i] = s.charCodeAt(i) & 0xff; // 存档只含 ASCII
  var rc = ex.ww_init(ptr, n);
  ex.ww_free(ptr);
  return rc;
}

// ---------------------------------------------------------------- 主循环与启动

function loop(t) {
  requestAnimationFrame(loop);
  var dt = lastT ? t - lastT : 0;
  lastT = t;
  ex.ww_frame(Math.max(0, Math.min(100, Math.round(dt))));
  if (ex.ww_save_dirty()) saveNow();
  present();
}

function fatal(msg) {
  console.error(msg);
  wx.showModal({ title: 'wwgame', content: String(msg), showCancel: false });
}

function start(result) {
  var inst = result.instance || result;
  ex = inst.exports;
  ex._initialize(); // reactor：先初始化 Go 运行时，再 ww_init；不调用 _start（2.9）
  setViewport();
  var rc = loadSave();
  if (rc !== 0) return fatal('ww_init failed: ' + rc);
  fbPtr = ex.ww_framebuffer();
  setupGL();
  wx.onTouchStart(touchHandler(0));
  wx.onTouchMove(touchHandler(1));
  wx.onTouchEnd(touchHandler(2));
  wx.onTouchCancel(touchHandler(2));
  wx.onHide(function () { if (ex && ex.ww_save_dirty()) saveNow(); });
  if (wx.onWindowResize) {
    wx.onWindowResize(function () {
      info = wx.getWindowInfo ? wx.getWindowInfo() : wx.getSystemInfoSync();
      dpr = info.pixelRatio || 1; // 2.9：窗口变化后 pixelRatio 也可能变（A190）
      canvas.width = Math.round(info.windowWidth * dpr);
      canvas.height = Math.round(info.windowHeight * dpr);
      setViewport();
    });
  }
  requestAnimationFrame(loop);
}

if (typeof WXWebAssembly === 'undefined') {
  wx.showModal({ title: '提示', content: '请升级微信', showCancel: false });
} else {
  WXWebAssembly.instantiate(WASM_PATH, { wasi_snapshot_preview1: wasi }).then(start, function (err) {
    fatal('wasm load failed: ' + err);
  });
}
