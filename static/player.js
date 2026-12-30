// static/player.js
// System: theronstein-site
// Keep music opt-in and local to the current tab. The résumé omits this script.
(() => {
  const player = document.querySelector('#player');
  const audio = player.querySelector('audio');
  const toggle = player.querySelector('#music');
  const options = player.querySelector('#music-options');
  const panel = player.querySelector('#music-panel');
  const volume = player.querySelector('#volume');
  const seek = player.querySelector('#seek');
  const status = player.querySelector('#music-status');
  const lights = document.querySelector('.lights');
  const key = 'portfolio-music';
  let active = false, position = 0, level = 0, frame, context, gain;
  let syncLights;

  /** Sample the playing track without feeding a second copy to the speakers.
   * @param {MediaElementAudioSourceNode} source
   */
  function connectLights(source) {
    const analyser = context.createAnalyser();
    analyser.fftSize = 2048;
    analyser.smoothingTimeConstant = .15;
    source.connect(analyser);
    const spectrum = new Float32Array(analyser.frequencyBinCount);
    const binHz = context.sampleRate / analyser.fftSize;
    const decayDbPerSecond = 7, contrastDb = 8, releaseMs = 160;
    const bands = Array.from(lights.querySelectorAll('[data-hz]'), lamp => ({
      lamp, end: Math.min(spectrum.length, Math.ceil(lamp.dataset.hz / binHz)),
      peak: -Infinity, brightness: 0
    }));
    const motion = matchMedia('(prefers-reduced-motion: no-preference)');
    let visible = true, pulse, last;

    /** @param {number} now Animation time in milliseconds. */
    function draw(now) {
      const elapsed = now - last;
      last = now;
      analyser.getFloatFrequencyData(spectrum);
      let bin = 1;
      for (const band of bands) {
        let db = -Infinity;
        while (bin < band.end) db = Math.max(db, spectrum[bin++]);
        // Follow each band's local peaks so quiet passages still register.
        // Let light linger briefly after an attack to soften sharp transients.
        band.peak = Math.max(db, band.peak - elapsed * decayDbPerSecond / 1000);
        const strength = db < -105 ? 0 : Math.max(0, 1 + (db - band.peak) / contrastDb);
        band.brightness = Math.max(strength, band.brightness - elapsed / releaseMs);
        band.lamp.setAttribute('opacity', band.brightness.toFixed(2));
      }
      lights.classList.add('synced');
      pulse = requestAnimationFrame(draw);
    }

    syncLights = () => {
      const on = visible && motion.matches && !document.hidden && context.state === 'running' &&
        !audio.muted && !audio.seeking && volume.valueAsNumber > 0 && player.classList.contains('playing');
      if (on && !pulse) {
        last = performance.now();
        for (const band of bands) {
          band.peak = -Infinity;
          band.brightness = 0;
        }
        pulse = requestAnimationFrame(draw);
      } else if (!on && pulse) {
        cancelAnimationFrame(pulse);
        pulse = null;
        lights.classList.remove('synced');
      }
    };
    motion.addEventListener('change', syncLights);
    context.addEventListener('statechange', syncLights);
    document.addEventListener('visibilitychange', syncLights);
    for (const event of ['volumechange', 'seeking', 'seeked']) audio.addEventListener(event, syncLights);
    if (window.IntersectionObserver) {
      new IntersectionObserver(([entry]) => {
        visible = entry.isIntersecting;
        syncLights();
      }).observe(lights);
    }
  }

  function showPanel(open) {
    options.setAttribute('aria-expanded', String(open));
    panel.hidden = !open;
    status.textContent = '';
  }
  options.addEventListener('click', () => showPanel(panel.hidden));
  document.addEventListener('pointerdown', e => {
    if (!player.contains(e.target)) showPanel(false);
  });
  player.addEventListener('focusout', e => {
    if (e.relatedTarget && !player.contains(e.relatedTarget)) showPanel(false);
  });
  player.addEventListener('keydown', e => {
    if (e.key === 'Escape' && !panel.hidden) {
      showPanel(false);
      options.focus();
    }
  });

  function clock(time) {
    return Math.floor(time / 60) + ':' + String(Math.floor(time % 60)).padStart(2, '0');
  }
  function updateTime() {
    if (!Number.isFinite(audio.duration)) return;
    player.querySelector('#timeline').hidden = false;
    seek.max = audio.duration;
    seek.value = audio.currentTime;
    const time = clock(audio.currentTime) + ' / ' + clock(audio.duration);
    seek.setAttribute('aria-valuetext', time);
    player.querySelector('#elapsed').textContent = time;
  }
  audio.addEventListener('loadedmetadata', updateTime);
  audio.addEventListener('timeupdate', updateTime);
  seek.addEventListener('input', () => {
    position = 0;
    audio.currentTime = seek.valueAsNumber;
  });

  function setLevel(value) {
    level = value;
    if (gain) gain.gain.value = value;
    else audio.volume = value;
  }
  function fade(target, duration) {
    cancelAnimationFrame(frame);
    const start = performance.now(), from = level;
    function step(now) {
      const t = Math.min(1, Math.max(0, (now - start) / duration));
      setLevel(from + (target - from) * t);
      if (t < 1) frame = requestAnimationFrame(step);
      else if (!active) audio.pause();
    }
    frame = requestAnimationFrame(step);
  }
  function updateVolume() {
    player.querySelector('#level').textContent = volume.value + '%';
    volume.setAttribute('aria-valuetext', volume.value + '%');
    if (active && !audio.paused) fade(volume.valueAsNumber / 100, 70);
    syncLights?.();
  }
  volume.addEventListener('input', updateVolume);

  /** @param {boolean} playing Whether audio is ready to animate. */
  function setPlaying(playing) {
    player.classList.toggle('playing', playing);
    syncLights?.();
  }
  function setActive(on) {
    active = on;
    toggle.setAttribute('aria-pressed', String(on));
    toggle.title = on ? 'Pause music' : 'Play music';
    setPlaying(on && !audio.paused && audio.readyState >= 3);
  }
  function stop() {
    cancelAnimationFrame(frame);
    setActive(false);
    audio.pause();
    setLevel(0);
  }
  /** Connect the media element only once, on the first request to play. */
  function prepareAudio() {
    audio.volume = 0;
    const fixedVolume = audio.volume !== 0;
    if ((!fixedVolume && !lights) || !window.AudioContext) return;
    let source;
    try {
      context = new AudioContext();
      source = context.createMediaElementSource(audio);
    } catch {
      context?.close();
      context = null;
      return; // Keep native playback when Web Audio is disabled.
    }
    // Some mobile browsers expose a fixed media volume.
    if (fixedVolume) {
      gain = context.createGain();
      gain.gain.value = 0;
      gain.connect(context.destination);
    }
    source.connect(gain || context.destination);
    if (lights) connectLights(source);
  }
  async function play() {
    status.textContent = '';
    setActive(true);
    try {
      if (!level && !context) prepareAudio();
      if (!audio.src) audio.src = audio.dataset.src;
      if (audio.error) audio.load();
      if (position) {
        audio.currentTime = position;
        position = 0;
      }
      await Promise.all([audio.play(), context?.resume()]);
      if (active) {
        setActive(true);
        fade(volume.valueAsNumber / 100, 850);
      }
    } catch (error) {
      if (!active || error.name === 'AbortError') return;
      stop();
      if (error.name !== 'NotAllowedError') {
        showPanel(false);
        status.textContent = 'Music unavailable. Press play to retry.';
      }
    }
  }

  toggle.addEventListener('click', () => {
    if (!active) play();
    else if (!level) stop();
    else {
      setActive(false);
      fade(0, 320);
    }
  });
  audio.addEventListener('pause', () => {
    if (audio.paused && active) stop();
  });
  // A background tab can suspend animation frames halfway through a requested pause.
  document.addEventListener('visibilitychange', () => {
    if (document.hidden && !active && !audio.paused) stop();
  });
  audio.addEventListener('waiting', () => setPlaying(false));
  audio.addEventListener('playing', () => setPlaying(active));

  // Save intent before stopping, including when the browser caches the page for Back.
  window.addEventListener('pagehide', () => {
    try {
      sessionStorage.setItem(key, JSON.stringify({
        active, volume: volume.value, position: position || audio.currentTime
      }));
    } catch { /* Playback still works when storage is disabled. */ }
    stop();
    showPanel(false);
  });
  window.addEventListener('pageshow', e => {
    let saved;
    try { saved = JSON.parse(sessionStorage.getItem(key)); } catch { /* Start silent. */ }
    if (saved) {
      volume.value = saved.volume;
      position = saved.position;
    }
    updateVolume();
    const navigation = performance.getEntriesByType('navigation')[0]?.type;
    if (saved?.active && (e.persisted || navigation === 'reload' || navigation === 'back_forward'
        || document.referrer.startsWith(location.origin + '/'))) play();
  });
  player.hidden = false;
})();
