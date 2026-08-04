import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  ChevronLeft,
  ChevronRight,
  Footprints,
  Info,
  Map as MapIcon,
  Maximize2,
  Minimize2,
  MousePointer2,
  Move3d,
  RotateCcw,
  ShieldCheck,
  Sparkles,
  X,
  ZoomIn,
  ZoomOut
} from 'lucide-react';
import type { PropertyListing } from '../types';
import { formatLKR } from './SharedComponents';

interface PanoramaHotspot {
  target: string;
  label: string;
  yaw: number;
  pitch: number;
  direction?: 'forward' | 'back' | 'branch';
}

interface PanoramaNode {
  id: string;
  image: string;
  area: string;
  initialYaw: number;
  sourceSupport: string;
  recordedFrame?: string;
  capturedAtSeconds?: number;
  position: { x: number; y: number };
  hotspots: PanoramaHotspot[];
}

interface PanoramaLandmark {
  id: string;
  label: string;
  position: { x: number; y: number };
}

interface Generative360Manifest {
  version: number;
  title: string;
  mode: 'generative-360';
  startNode: string;
  cover: string;
  disclosure: string;
  floorPlanConstraint: string;
  landmarks?: PanoramaLandmark[];
  privacy: {
    embeddedLocationRemoved: boolean;
    exactAddressExposed: boolean;
    audioRemoved: boolean;
    peopleRemoved: boolean;
  };
  nodes: PanoramaNode[];
}

interface RecordedWalkTourViewerProps {
  property: PropertyListing;
  onExitTour: () => void;
}

interface PanoramaCanvasProps {
  image: string;
  yaw: number;
  pitch: number;
  fov: number;
  onLoaded: () => void;
}

const TAU = Math.PI * 2;
const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value));
const normalizeAngle = (value: number) => {
  let angle = value % TAU;
  if (angle > Math.PI) angle -= TAU;
  if (angle < -Math.PI) angle += TAU;
  return angle;
};

function compileShader(gl: WebGLRenderingContext, type: number, source: string) {
  const shader = gl.createShader(type);
  if (!shader) throw new Error('Unable to create panorama shader');
  gl.shaderSource(shader, source);
  gl.compileShader(shader);
  if (!gl.getShaderParameter(shader, gl.COMPILE_STATUS)) {
    const message = gl.getShaderInfoLog(shader) || 'Panorama shader compilation failed';
    gl.deleteShader(shader);
    throw new Error(message);
  }
  return shader;
}

function PanoramaCanvas({ image, yaw, pitch, fov, onLoaded }: PanoramaCanvasProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const drawRef = useRef<(() => void) | null>(null);
  const cameraRef = useRef({ yaw, pitch, fov });
  const onLoadedRef = useRef(onLoaded);
  const [renderError, setRenderError] = useState('');

  useEffect(() => {
    cameraRef.current = { yaw, pitch, fov };
    drawRef.current?.();
  }, [fov, pitch, yaw]);

  useEffect(() => {
    onLoadedRef.current = onLoaded;
  }, [onLoaded]);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const gl = canvas.getContext('webgl', {
      alpha: false,
      antialias: true,
      depth: false,
      preserveDrawingBuffer: true,
      powerPreference: 'high-performance'
    });
    if (!gl) {
      setRenderError('WebGL is required for the 360° viewer');
      return;
    }

    try {
      const vertexShader = compileShader(gl, gl.VERTEX_SHADER, `
        attribute vec2 a_position;
        varying vec2 v_position;
        void main() {
          v_position = a_position;
          gl_Position = vec4(a_position, 0.0, 1.0);
        }
      `);
      const fragmentShader = compileShader(gl, gl.FRAGMENT_SHADER, `
        precision highp float;
        varying vec2 v_position;
        uniform sampler2D u_panorama;
        uniform float u_yaw;
        uniform float u_pitch;
        uniform float u_fov;
        uniform float u_aspect;

        void main() {
          float tangent = tan(u_fov * 0.5);
          vec3 ray = normalize(vec3(v_position.x * tangent * u_aspect, v_position.y * tangent, -1.0));

          float cp = cos(u_pitch);
          float sp = sin(u_pitch);
          vec3 pitched = vec3(ray.x, cp * ray.y - sp * ray.z, sp * ray.y + cp * ray.z);

          float cy = cos(u_yaw);
          float sy = sin(u_yaw);
          vec3 world = vec3(cy * pitched.x - sy * pitched.z, pitched.y, sy * pitched.x + cy * pitched.z);

          float longitude = atan(world.x, -world.z);
          float latitude = asin(clamp(world.y, -1.0, 1.0));
          vec2 uv = vec2(fract(longitude / 6.28318530718 + 0.5), 0.5 - latitude / 3.14159265359);
          gl_FragColor = texture2D(u_panorama, uv);
        }
      `);
      const program = gl.createProgram();
      if (!program) throw new Error('Unable to create panorama program');
      gl.attachShader(program, vertexShader);
      gl.attachShader(program, fragmentShader);
      gl.linkProgram(program);
      if (!gl.getProgramParameter(program, gl.LINK_STATUS)) {
        throw new Error(gl.getProgramInfoLog(program) || 'Unable to link panorama renderer');
      }
      gl.useProgram(program);

      const buffer = gl.createBuffer();
      gl.bindBuffer(gl.ARRAY_BUFFER, buffer);
      gl.bufferData(gl.ARRAY_BUFFER, new Float32Array([-1, -1, 1, -1, -1, 1, -1, 1, 1, -1, 1, 1]), gl.STATIC_DRAW);
      const positionLocation = gl.getAttribLocation(program, 'a_position');
      gl.enableVertexAttribArray(positionLocation);
      gl.vertexAttribPointer(positionLocation, 2, gl.FLOAT, false, 0, 0);

      const texture = gl.createTexture();
      gl.activeTexture(gl.TEXTURE0);
      gl.bindTexture(gl.TEXTURE_2D, texture);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
      gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
      gl.uniform1i(gl.getUniformLocation(program, 'u_panorama'), 0);

      const yawLocation = gl.getUniformLocation(program, 'u_yaw');
      const pitchLocation = gl.getUniformLocation(program, 'u_pitch');
      const fovLocation = gl.getUniformLocation(program, 'u_fov');
      const aspectLocation = gl.getUniformLocation(program, 'u_aspect');

      const resize = () => {
        const pixelRatio = Math.min(window.devicePixelRatio || 1, 2);
        const width = Math.max(1, Math.round(canvas.clientWidth * pixelRatio));
        const height = Math.max(1, Math.round(canvas.clientHeight * pixelRatio));
        if (canvas.width !== width || canvas.height !== height) {
          canvas.width = width;
          canvas.height = height;
        }
        gl.viewport(0, 0, width, height);
      };

      const draw = () => {
        resize();
        const camera = cameraRef.current;
        gl.useProgram(program);
        gl.uniform1f(yawLocation, camera.yaw);
        gl.uniform1f(pitchLocation, camera.pitch);
        gl.uniform1f(fovLocation, camera.fov * Math.PI / 180);
        gl.uniform1f(aspectLocation, canvas.width / canvas.height);
        gl.drawArrays(gl.TRIANGLES, 0, 6);
      };
      drawRef.current = draw;

      const panorama = new Image();
      panorama.decoding = 'async';
      panorama.onload = () => {
        gl.bindTexture(gl.TEXTURE_2D, texture);
        gl.pixelStorei(gl.UNPACK_FLIP_Y_WEBGL, 0);
        gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGB, gl.RGB, gl.UNSIGNED_BYTE, panorama);
        draw();
        onLoadedRef.current();
      };
      panorama.onerror = () => setRenderError('The 360° panorama could not be loaded');
      panorama.src = image;

      const observer = new ResizeObserver(draw);
      observer.observe(canvas);
      return () => {
        observer.disconnect();
        drawRef.current = null;
        gl.deleteTexture(texture);
        gl.deleteBuffer(buffer);
        gl.deleteProgram(program);
        gl.deleteShader(vertexShader);
        gl.deleteShader(fragmentShader);
      };
    } catch (error) {
      setRenderError(error instanceof Error ? error.message : 'The panorama renderer failed');
    }
  }, [image]);

  if (renderError) {
    return <div className="absolute inset-0 grid place-items-center bg-[#050912] px-5 text-center text-sm text-rose-200">{renderError}</div>;
  }

  return <canvas ref={canvasRef} data-testid="generative-360-canvas" className="absolute inset-0 h-full w-full" aria-label="Interactive 360 degree home panorama" />;
}

function projectHotspot(hotspot: PanoramaHotspot, yaw: number, pitch: number, fov: number, aspect: number) {
  const cosPitch = Math.cos(hotspot.pitch);
  const worldX = Math.sin(hotspot.yaw) * cosPitch;
  const worldY = Math.sin(hotspot.pitch);
  const worldZ = -Math.cos(hotspot.yaw) * cosPitch;

  const cy = Math.cos(yaw);
  const sy = Math.sin(yaw);
  const yawX = cy * worldX + sy * worldZ;
  const yawY = worldY;
  const yawZ = -sy * worldX + cy * worldZ;

  const cp = Math.cos(pitch);
  const sp = Math.sin(pitch);
  const cameraX = yawX;
  const cameraY = cp * yawY + sp * yawZ;
  const cameraZ = -sp * yawY + cp * yawZ;
  if (cameraZ >= -0.05) return null;

  const tangent = Math.tan((fov * Math.PI / 180) / 2);
  const x = cameraX / -cameraZ / (tangent * aspect);
  const y = cameraY / -cameraZ / tangent;
  if (Math.abs(x) > 1.25 || Math.abs(y) > 1.25) return null;
  return {
    left: clamp((x * 0.5 + 0.5) * 100, 7, 93),
    top: clamp((0.5 - y * 0.5) * 100, 16, 68)
  };
}

export function RecordedWalkTourViewer({ property, onExitTour }: RecordedWalkTourViewerProps) {
  const shellRef = useRef<HTMLDivElement>(null);
  const stageRef = useRef<HTMLDivElement>(null);
  const dragRef = useRef<{ x: number; y: number; yaw: number; pitch: number } | null>(null);
  const cameraRef = useRef({ yaw: 0, pitch: 0 });
  const transitionTimersRef = useRef<number[]>([]);
  const [manifest, setManifest] = useState<Generative360Manifest | null>(null);
  const [loadError, setLoadError] = useState('');
  const [currentNodeId, setCurrentNodeId] = useState('');
  const [yaw, setYaw] = useState(0);
  const [pitch, setPitch] = useState(0);
  const [fov, setFov] = useState(76);
  const [viewport, setViewport] = useState({ width: 1, height: 1 });
  const [isPanoramaReady, setIsPanoramaReady] = useState(false);
  const [isTransitioning, setIsTransitioning] = useState(false);
  const [showDetails, setShowDetails] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    fetch(property.walkTourManifestUrl || '', { signal: controller.signal, cache: 'no-store' })
      .then(response => {
        if (!response.ok) throw new Error(`Tour manifest returned ${response.status}`);
        return response.json() as Promise<Generative360Manifest>;
      })
      .then(data => {
        if (data.mode !== 'generative-360' || !data.nodes.length) throw new Error('The generative 360° manifest is incomplete');
        const start = data.nodes.find(node => node.id === data.startNode) || data.nodes[0];
        setManifest(data);
        setCurrentNodeId(start.id);
        setYaw(start.initialYaw);
        cameraRef.current = { yaw: start.initialYaw, pitch: 0 };
        data.nodes.forEach(node => {
          const preload = new Image();
          preload.src = node.image;
        });
      })
      .catch(error => {
        if (!controller.signal.aborted) setLoadError(error instanceof Error ? error.message : 'Unable to load the 360° tour');
      });
    return () => controller.abort();
  }, [property.walkTourManifestUrl]);

  useEffect(() => {
    cameraRef.current = { yaw, pitch };
  }, [pitch, yaw]);

  useEffect(() => {
    const element = stageRef.current;
    if (!element) return;
    const update = () => setViewport({ width: Math.max(1, element.clientWidth), height: Math.max(1, element.clientHeight) });
    update();
    const observer = new ResizeObserver(update);
    observer.observe(element);
    return () => observer.disconnect();
  }, [manifest]);

  useEffect(() => {
    const handleFullscreen = () => setIsFullscreen(document.fullscreenElement === shellRef.current);
    document.addEventListener('fullscreenchange', handleFullscreen);
    return () => document.removeEventListener('fullscreenchange', handleFullscreen);
  }, []);

  useEffect(() => () => transitionTimersRef.current.forEach(timer => window.clearTimeout(timer)), []);

  const currentNode = useMemo(() => manifest?.nodes.find(node => node.id === currentNodeId) || null, [currentNodeId, manifest]);
  const currentNodeIndex = useMemo(() => manifest?.nodes.findIndex(node => node.id === currentNodeId) ?? -1, [currentNodeId, manifest]);
  const mapGeometry = useMemo(() => {
    if (!manifest) return { nodes: new Map<string, { left: number; top: number }>(), edges: [] as Array<{ from: string; to: string }>, landmarks: [] as Array<PanoramaLandmark & { left: number; top: number }> };
    const positions = [...manifest.nodes.map(node => node.position), ...(manifest.landmarks || []).map(landmark => landmark.position)];
    const minX = Math.min(...positions.map(position => position.x));
    const maxX = Math.max(...positions.map(position => position.x));
    const minY = Math.min(...positions.map(position => position.y));
    const maxY = Math.max(...positions.map(position => position.y));
    const width = Math.max(1, maxX - minX);
    const height = Math.max(1, maxY - minY);
    const project = (position: { x: number; y: number }) => ({
      left: 8 + ((position.x - minX) / width) * 84,
      top: 8 + ((position.y - minY) / height) * 84
    });
    const nodes = new Map(manifest.nodes.map(node => [node.id, project(node.position)]));
    const seen = new Set<string>();
    const edges: Array<{ from: string; to: string }> = [];
    manifest.nodes.forEach(node => node.hotspots.forEach(hotspot => {
      const key = [node.id, hotspot.target].sort().join('|');
      if (!seen.has(key) && nodes.has(hotspot.target)) {
        seen.add(key);
        edges.push({ from: node.id, to: hotspot.target });
      }
    }));
    return {
      nodes,
      edges,
      landmarks: (manifest.landmarks || []).map(landmark => ({ ...landmark, ...project(landmark.position) }))
    };
  }, [manifest]);
  const aspect = viewport.width / viewport.height;

  const navigateTo = useCallback((targetId: string) => {
    if (!manifest || targetId === currentNodeId || isTransitioning) return;
    const target = manifest.nodes.find(node => node.id === targetId);
    if (!target) return;
    setIsTransitioning(true);
    const swapTimer = window.setTimeout(() => {
      setIsPanoramaReady(false);
      setCurrentNodeId(target.id);
      setYaw(target.initialYaw);
      setPitch(0);
      setFov(76);
      cameraRef.current = { yaw: target.initialYaw, pitch: 0 };
      const revealTimer = window.setTimeout(() => setIsTransitioning(false), 180);
      transitionTimersRef.current.push(revealTimer);
    }, 180);
    transitionTimersRef.current.push(swapTimer);
  }, [currentNodeId, isTransitioning, manifest]);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) return;
      const key = event.key.toLowerCase();
      if (key === 'arrowleft' || key === 'a') {
        event.preventDefault();
        setYaw(value => normalizeAngle(value - 0.08));
      } else if (key === 'arrowright' || key === 'd') {
        event.preventDefault();
        setYaw(value => normalizeAngle(value + 0.08));
      } else if (key === 'arrowup') {
        event.preventDefault();
        setPitch(value => clamp(value + 0.06, -1.2, 1.2));
      } else if (key === 'arrowdown') {
        event.preventDefault();
        setPitch(value => clamp(value - 0.06, -1.2, 1.2));
      } else if (key === 'w' && currentNode?.hotspots[0]) {
        event.preventDefault();
        navigateTo(currentNode.hotspots[0].target);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [currentNode, navigateTo]);

  const resetView = () => {
    const nextYaw = currentNode?.initialYaw || 0;
    setYaw(nextYaw);
    setPitch(0);
    setFov(76);
  };

  const toggleFullscreen = async () => {
    if (document.fullscreenElement) await document.exitFullscreen();
    else await shellRef.current?.requestFullscreen?.();
  };

  if (loadError) {
    return (
      <div className="fixed inset-0 z-50 grid place-items-center bg-[#050912] px-5 text-white">
        <div className="max-w-md rounded-3xl border border-rose-300/20 bg-white/5 p-8 text-center">
          <Info className="mx-auto h-8 w-8 text-rose-300" />
          <h1 className="mt-4 text-xl font-semibold">The 360° home tour could not load</h1>
          <p className="mt-2 text-sm text-white/55">{loadError}</p>
          <button type="button" onClick={onExitTour} className="mt-6 rounded-xl bg-white px-4 py-2 text-sm font-bold text-slate-950">Return to listing</button>
        </div>
      </div>
    );
  }

  if (!manifest || !currentNode) {
    return <div className="fixed inset-0 z-50 grid place-items-center bg-[#050912] text-white"><div className="text-center"><Footprints className="mx-auto h-10 w-10 animate-pulse text-[#f7ff00]" /><p className="mt-4 text-sm font-semibold">Building the 360° home view…</p></div></div>;
  }

  const backwardHotspot = currentNode.hotspots.find(hotspot => hotspot.direction === 'back');
  const forwardHotspot = currentNode.hotspots.find(hotspot => hotspot.direction === 'forward') || currentNode.hotspots.find(hotspot => hotspot.direction !== 'back');

  return (
    <div ref={shellRef} data-testid="generative-360-viewer" data-current-node={currentNode.id} data-station-count={manifest.nodes.length} data-panorama-ready={isPanoramaReady ? 'true' : 'false'} data-yaw={yaw.toFixed(4)} className="fixed inset-0 z-50 flex flex-col overflow-hidden bg-[#04070d] text-white select-none">
      <header className="relative z-40 flex h-[66px] shrink-0 items-center justify-between border-b border-white/10 bg-[#07101f]/95 px-3 backdrop-blur-2xl sm:px-5">
        <div className="flex min-w-0 items-center gap-3">
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl bg-[#f7ff00]"><img src="/walkestate-mark.svg" alt="" className="h-6 w-6" /></span>
          <div className="min-w-0">
            <div className="flex items-center gap-2 text-[9px] font-bold uppercase tracking-[0.16em] text-[#f7ff00] sm:text-[10px]"><ShieldCheck className="h-3.5 w-3.5" /><span>AI-completed 360° Street View</span></div>
            <h1 className="truncate text-sm font-semibold sm:text-base">{property.title}</h1>
          </div>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <div className="mr-2 hidden text-right md:block"><div className="text-[9px] font-bold uppercase tracking-[0.15em] text-white/40">Listing</div><div className="text-sm font-semibold text-[#f7ff00]">{formatLKR(property.priceLKR)}</div></div>
          <button type="button" onClick={() => setShowDetails(value => !value)} aria-label="Show tour details" className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-white/5 hover:bg-white/10"><Info className="h-4 w-4" /></button>
          <button type="button" onClick={() => void toggleFullscreen()} aria-label={isFullscreen ? 'Exit full screen' : 'Open full screen'} className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-white/5 hover:bg-white/10">{isFullscreen ? <Minimize2 className="h-4 w-4" /> : <Maximize2 className="h-4 w-4" />}</button>
          <button type="button" onClick={onExitTour} aria-label="Exit walkthrough" className="flex h-10 items-center gap-2 rounded-xl border border-white/10 bg-white/5 px-3 text-xs font-semibold hover:bg-white/10"><X className="h-4 w-4" /><span className="hidden sm:inline">Exit</span></button>
        </div>
      </header>

      <div
        ref={stageRef}
        className="relative min-h-0 flex-1 touch-none overflow-hidden bg-black cursor-grab active:cursor-grabbing"
        onPointerDown={event => {
          if ((event.target as HTMLElement).closest('button')) return;
          dragRef.current = { x: event.clientX, y: event.clientY, yaw: cameraRef.current.yaw, pitch: cameraRef.current.pitch };
          event.currentTarget.setPointerCapture(event.pointerId);
        }}
        onPointerMove={event => {
          if (!dragRef.current) return;
          const nextYaw = normalizeAngle(dragRef.current.yaw - (event.clientX - dragRef.current.x) * 0.0045);
          const nextPitch = clamp(dragRef.current.pitch + (event.clientY - dragRef.current.y) * 0.0038, -1.2, 1.2);
          setYaw(nextYaw);
          setPitch(nextPitch);
        }}
        onPointerUp={event => {
          dragRef.current = null;
          if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId);
        }}
        onPointerCancel={() => { dragRef.current = null; }}
        onWheel={event => {
          event.preventDefault();
          setFov(value => clamp(value + event.deltaY * 0.035, 38, 96));
        }}
      >
        <PanoramaCanvas image={currentNode.image} yaw={yaw} pitch={pitch} fov={fov} onLoaded={() => setIsPanoramaReady(true)} />
        <div className="pointer-events-none absolute inset-x-0 top-0 h-28 bg-gradient-to-b from-black/55 to-transparent" />
        <div className="pointer-events-none absolute inset-x-0 bottom-0 h-48 bg-gradient-to-t from-black/70 to-transparent" />
        <div className={`pointer-events-none absolute inset-0 z-30 bg-black transition-opacity duration-200 ${isTransitioning ? 'opacity-100' : 'opacity-0'}`} />

        {currentNode.hotspots.map(hotspot => {
          const screen = projectHotspot(hotspot, yaw, pitch, fov, aspect);
          if (!screen) return null;
          return (
            <button
              key={`${currentNode.id}-${hotspot.target}`}
              type="button"
              data-testid={`pano-hotspot-${hotspot.target}`}
              onClick={event => { event.stopPropagation(); navigateTo(hotspot.target); }}
              style={{ left: `${screen.left}%`, top: `${screen.top}%` }}
              className="absolute z-20 -translate-x-1/2 -translate-y-1/2 group"
              aria-label={`Walk to ${hotspot.label}`}
            >
              <span className="relative flex h-16 w-16 items-center justify-center rounded-full border border-white/55 bg-white/15 shadow-[0_10px_40px_rgba(0,0,0,.45)] backdrop-blur-sm transition group-hover:scale-110 group-hover:bg-[#f7ff00]/90">
                <span className="absolute inset-2 rounded-full border border-white/40" />
                <Footprints className="relative h-6 w-6 text-white group-hover:text-slate-950" />
              </span>
              <span className="mt-1.5 inline-flex whitespace-nowrap rounded-full border border-white/15 bg-black/75 px-3 py-1 text-[10px] font-bold uppercase tracking-[0.12em] text-white shadow-lg backdrop-blur-md group-hover:text-[#f7ff00]">{hotspot.label}</span>
            </button>
          );
        })}

        <div className="absolute left-3 top-3 z-20 rounded-xl border border-white/10 bg-black/60 px-3 py-2 backdrop-blur-md sm:left-5 sm:top-5">
          <span className="text-[10px] font-bold uppercase tracking-[0.14em] text-[#f7ff00]">{currentNode.area}</span>
          <span className="mt-1 flex items-center gap-1.5 text-[10px] text-white/55"><Move3d className="h-3 w-3" /> Station {currentNodeIndex + 1} of {manifest.nodes.length} · drag to look 360°</span>
        </div>

        <div className="absolute right-3 top-3 z-20 flex flex-col gap-2 sm:right-5 sm:top-5">
          <button type="button" onClick={() => setFov(value => clamp(value - 8, 38, 96))} aria-label="Zoom in" className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-black/60 backdrop-blur hover:bg-black/80"><ZoomIn className="h-4 w-4" /></button>
          <button type="button" onClick={() => setFov(value => clamp(value + 8, 38, 96))} aria-label="Zoom out" className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-black/60 backdrop-blur hover:bg-black/80"><ZoomOut className="h-4 w-4" /></button>
          <button type="button" data-testid="pano-reset-view" onClick={resetView} aria-label="Reset view" className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-black/60 backdrop-blur hover:bg-black/80"><RotateCcw className="h-4 w-4" /></button>
        </div>

        <div className="absolute inset-x-3 bottom-3 z-20 mx-auto max-w-3xl rounded-2xl border border-white/10 bg-[#07101f]/86 p-3 shadow-2xl backdrop-blur-xl sm:inset-x-6 sm:bottom-5">
          <div className="mb-2 grid grid-cols-[1fr_auto_1fr] items-center gap-2">
            <button type="button" data-testid="pano-step-back" disabled={!backwardHotspot || isTransitioning} onClick={() => backwardHotspot && navigateTo(backwardHotspot.target)} className="flex min-w-0 items-center justify-center gap-1 rounded-xl border border-white/10 bg-white/5 px-3 py-2 text-[10px] font-bold uppercase tracking-[0.1em] text-white/70 transition hover:bg-white/10 disabled:cursor-not-allowed disabled:opacity-30"><ChevronLeft className="h-4 w-4" /><span className="truncate">{backwardHotspot?.label || 'Start'}</span></button>
            <span className="rounded-lg bg-black/35 px-2 py-1 text-[9px] font-bold uppercase tracking-[0.12em] text-[#f7ff00]">Walk</span>
            <button type="button" data-testid="pano-step-forward" disabled={!forwardHotspot || isTransitioning} onClick={() => forwardHotspot && navigateTo(forwardHotspot.target)} className="flex min-w-0 items-center justify-center gap-1 rounded-xl border border-[#f7ff00]/25 bg-[#f7ff00]/10 px-3 py-2 text-[10px] font-bold uppercase tracking-[0.1em] text-[#f7ff00] transition hover:bg-[#f7ff00]/20 disabled:cursor-not-allowed disabled:opacity-30"><span className="truncate">{forwardHotspot?.label || 'End of recorded path'}</span><ChevronRight className="h-4 w-4" /></button>
          </div>
          <div className="flex items-center gap-2 overflow-x-auto pb-1">
            <div className="mr-1 hidden items-center gap-2 border-r border-white/10 pr-3 text-[10px] text-white/45 sm:flex"><MousePointer2 className="h-4 w-4 text-[#f7ff00]" /><span>Click the floor markers</span></div>
            {manifest.nodes.map(node => (
              <button key={node.id} type="button" data-testid={`pano-room-${node.id}`} onClick={() => navigateTo(node.id)} className={`shrink-0 rounded-xl border px-3 py-2 text-[10px] font-bold uppercase tracking-[0.1em] transition ${node.id === currentNode.id ? 'border-[#f7ff00] bg-[#f7ff00] text-slate-950' : 'border-white/10 bg-white/5 text-white/60 hover:bg-white/10 hover:text-white'}`}>{node.area}</button>
            ))}
          </div>
          <div className="mt-2 flex items-center justify-between gap-3 border-t border-white/10 pt-2 text-[10px] text-white/45">
            <span>{isPanoramaReady ? `${manifest.nodes.length} source-locked walking stations ready` : 'Loading panorama…'}</span>
            <span className="hidden sm:inline">Drag · scroll to zoom · click a floor marker · WASD/arrow keys</span>
          </div>
        </div>

        <div className="absolute bottom-28 left-3 z-20 hidden w-36 rounded-2xl border border-white/10 bg-black/65 p-3 backdrop-blur-md lg:block">
          <div className="mb-2 flex items-center gap-1.5 text-[9px] font-bold uppercase tracking-[0.14em] text-white/45"><MapIcon className="h-3.5 w-3.5 text-[#f7ff00]" /> Floor topology</div>
          <div className="relative h-24 rounded-xl border border-white/10 bg-white/5">
            <svg className="pointer-events-none absolute inset-0 h-full w-full" aria-hidden="true">
              {mapGeometry.edges.map(edge => {
                const from = mapGeometry.nodes.get(edge.from);
                const to = mapGeometry.nodes.get(edge.to);
                if (!from || !to) return null;
                return <line key={`${edge.from}-${edge.to}`} x1={`${from.left}%`} y1={`${from.top}%`} x2={`${to.left}%`} y2={`${to.top}%`} stroke="rgba(255,255,255,.28)" strokeWidth="1.5" vectorEffect="non-scaling-stroke" />;
              })}
            </svg>
            {mapGeometry.landmarks.map(landmark => <span key={landmark.id} title={landmark.label} style={{ left: `${landmark.left}%`, top: `${landmark.top}%` }} className="absolute h-2 w-2 -translate-x-1/2 -translate-y-1/2 rotate-45 border border-amber-200/70 bg-amber-300/25" />)}
            {manifest.nodes.map(node => (
              <button key={node.id} type="button" onClick={() => navigateTo(node.id)} aria-label={`Jump to ${node.area}`} style={{ left: `${mapGeometry.nodes.get(node.id)?.left ?? 50}%`, top: `${mapGeometry.nodes.get(node.id)?.top ?? 50}%` }} className={`absolute h-2.5 w-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full ring-[3px] transition ${node.id === currentNode.id ? 'bg-[#f7ff00] ring-[#f7ff00]/20' : 'bg-white/60 ring-white/10 hover:bg-white'}`} />
            ))}
          </div>
        </div>

        {showDetails && (
          <aside className="absolute right-3 top-3 z-40 w-[min(380px,calc(100%-1.5rem))] rounded-2xl border border-white/10 bg-[#07101f]/96 p-5 shadow-2xl backdrop-blur-2xl sm:right-16 sm:top-5">
            <div className="flex items-start justify-between gap-4"><div><p className="text-[10px] font-bold uppercase tracking-[0.16em] text-[#f7ff00]">Generative reconstruction</p><h2 className="mt-1 text-base font-semibold">360° completion with fixed topology</h2></div><button type="button" onClick={() => setShowDetails(false)} aria-label="Close details"><X className="h-4 w-4 text-white/50" /></button></div>
            <p className="mt-3 text-xs leading-relaxed text-white/65">{manifest.disclosure}</p>
            <div className="mt-4 space-y-2 border-t border-white/10 pt-4 text-[11px] text-white/55">
              <p><strong className="text-white/80">Floor plan:</strong> {manifest.floorPlanConstraint}</p>
              <p><strong className="text-white/80">Look:</strong> drag freely in every direction; scroll or pinch to zoom.</p>
              <p><strong className="text-white/80">Move:</strong> click the floor markers or use the room strip and mini-map.</p>
              <p><strong className="text-white/80">Completion:</strong> photographed features anchor the scene; unseen surfaces are AI-inferred.</p>
              {typeof currentNode.capturedAtSeconds === 'number' && <p><strong className="text-white/80">Video anchor:</strong> {currentNode.capturedAtSeconds.toFixed(1)} seconds into the supplied recording.</p>}
            </div>
            {currentNode.recordedFrame && <div className="mt-4 overflow-hidden rounded-xl border border-white/10 bg-black/30"><img src={currentNode.recordedFrame} alt={`Recorded source frame for ${currentNode.area}`} className="max-h-44 w-full object-contain" /><p className="border-t border-white/10 px-3 py-2 text-[9px] uppercase tracking-[0.12em] text-white/45">Exact recorded frame · floor-plan evidence</p></div>}
            <div className="mt-4 rounded-xl border border-[#f7ff00]/15 bg-[#f7ff00]/5 p-3 text-[10px] leading-relaxed text-white/60"><Sparkles className="mr-1 inline h-3.5 w-3.5 text-[#f7ff00]" />{currentNode.sourceSupport}</div>
          </aside>
        )}
      </div>
    </div>
  );
}
