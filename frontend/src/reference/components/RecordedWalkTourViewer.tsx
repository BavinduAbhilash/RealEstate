import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  ChevronLeft,
  ChevronRight,
  Footprints,
  Info,
  Maximize2,
  Minimize2,
  Pause,
  Play,
  RotateCcw,
  ShieldCheck,
  X,
  ZoomIn,
  ZoomOut
} from 'lucide-react';
import type { PropertyListing } from '../types';
import { formatLKR } from './SharedComponents';

interface StreetViewNode {
  id: string;
  image: string;
  area: string;
  capturedAtSeconds: number;
  previous: string | null;
  next: string | null;
}

interface SourceStreetViewManifest {
  version: number;
  title: string;
  mode: 'source-streetview';
  viewpointCount: number;
  durationSeconds: number;
  cover: string;
  disclosure: string;
  privacy: {
    embeddedLocationRemoved: boolean;
    exactAddressExposed: boolean;
    audioRemoved: boolean;
  };
  areas: string[];
  nodes: StreetViewNode[];
}

interface RecordedWalkTourViewerProps {
  property: PropertyListing;
  onExitTour: () => void;
}

type MoveDirection = -1 | 0 | 1;

const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value));

export function RecordedWalkTourViewer({ property, onExitTour }: RecordedWalkTourViewerProps) {
  const shellRef = useRef<HTMLDivElement>(null);
  const dragRef = useRef<{ x: number; y: number; panX: number; panY: number } | null>(null);
  const movementRef = useRef<MoveDirection>(0);
  const currentIndexRef = useRef(0);
  const [manifest, setManifest] = useState<SourceStreetViewManifest | null>(null);
  const [loadError, setLoadError] = useState('');
  const [currentIndex, setCurrentIndex] = useState(0);
  const [movement, setMovement] = useState<MoveDirection>(0);
  const [zoom, setZoom] = useState(1);
  const [panX, setPanX] = useState(0);
  const [panY, setPanY] = useState(0);
  const [showDetails, setShowDetails] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    fetch(property.walkTourManifestUrl || '', { signal: controller.signal, cache: 'no-store' })
      .then(response => {
        if (!response.ok) throw new Error(`Tour manifest returned ${response.status}`);
        return response.json() as Promise<SourceStreetViewManifest>;
      })
      .then(data => {
        if (data.mode !== 'source-streetview' || !data.nodes.length) throw new Error('The source Street View manifest is incomplete');
        setManifest(data);
      })
      .catch(error => {
        if (!controller.signal.aborted) setLoadError(error instanceof Error ? error.message : 'Unable to load the Street View walk');
      });
    return () => controller.abort();
  }, [property.walkTourManifestUrl]);

  const currentNode = manifest?.nodes[currentIndex];
  const progress = manifest && manifest.nodes.length > 1 ? (currentIndex / (manifest.nodes.length - 1)) * 100 : 0;
  const areaStops = useMemo(() => {
    if (!manifest) return [];
    return manifest.nodes.reduce<{ area: string; index: number }[]>((stops, node, index) => {
      if (!stops.some(stop => stop.area === node.area)) stops.push({ area: node.area, index });
      return stops;
    }, []);
  }, [manifest]);

  useEffect(() => {
    currentIndexRef.current = currentIndex;
  }, [currentIndex]);

  const moveBy = useCallback((direction: Exclude<MoveDirection, 0>) => {
    if (!manifest) return;
    const next = clamp(currentIndexRef.current + direction, 0, manifest.nodes.length - 1);
    if (next === currentIndexRef.current) {
      movementRef.current = 0;
      setMovement(0);
      return;
    }
    currentIndexRef.current = next;
    setCurrentIndex(next);
    setPanX(0);
    setPanY(0);
  }, [manifest]);

  const startMoving = useCallback((direction: Exclude<MoveDirection, 0>) => {
    movementRef.current = direction;
    setMovement(direction);
    moveBy(direction);
  }, [moveBy]);

  const stopMoving = useCallback(() => {
    movementRef.current = 0;
    setMovement(0);
  }, []);

  useEffect(() => {
    if (!movement) return;
    let frame = 0;
    let previous = performance.now();
    const tick = (now: number) => {
      if (now - previous >= 250) {
        moveBy(movement);
        previous = now;
      }
      frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [moveBy, movement]);

  useEffect(() => {
    if (!manifest) return;
    [currentIndex - 1, currentIndex + 1]
      .filter(index => index >= 0 && index < manifest.nodes.length)
      .forEach(index => {
        const image = new Image();
        image.src = manifest.nodes[index].image;
      });
  }, [currentIndex, manifest]);

  useEffect(() => {
    const handleDown = (event: KeyboardEvent) => {
      if (event.repeat || event.target instanceof HTMLInputElement || event.target instanceof HTMLTextAreaElement) return;
      const key = event.key.toLowerCase();
      if (key === 'w' || key === 'arrowup') {
        event.preventDefault();
        startMoving(1);
      } else if (key === 's' || key === 'arrowdown') {
        event.preventDefault();
        startMoving(-1);
      }
    };
    const handleUp = (event: KeyboardEvent) => {
      const key = event.key.toLowerCase();
      if (['w', 's', 'arrowup', 'arrowdown'].includes(key)) stopMoving();
    };
    window.addEventListener('keydown', handleDown);
    window.addEventListener('keyup', handleUp);
    window.addEventListener('blur', stopMoving);
    return () => {
      window.removeEventListener('keydown', handleDown);
      window.removeEventListener('keyup', handleUp);
      window.removeEventListener('blur', stopMoving);
    };
  }, [startMoving, stopMoving]);

  useEffect(() => {
    const handleFullscreen = () => setIsFullscreen(document.fullscreenElement === shellRef.current);
    document.addEventListener('fullscreenchange', handleFullscreen);
    return () => document.removeEventListener('fullscreenchange', handleFullscreen);
  }, []);

  const toggleFullscreen = async () => {
    if (document.fullscreenElement) await document.exitFullscreen();
    else await shellRef.current?.requestFullscreen?.();
  };

  if (loadError) {
    return (
      <div className="fixed inset-0 z-50 grid place-items-center bg-[#050912] px-5 text-white">
        <div className="max-w-md rounded-3xl border border-rose-300/20 bg-white/5 p-8 text-center">
          <Info className="mx-auto h-8 w-8 text-rose-300" />
          <h1 className="mt-4 text-xl font-semibold">The source Street View walk could not load</h1>
          <p className="mt-2 text-sm text-white/55">{loadError}</p>
          <button type="button" onClick={onExitTour} className="mt-6 rounded-xl bg-white px-4 py-2 text-sm font-bold text-slate-950">Return to listing</button>
        </div>
      </div>
    );
  }

  if (!manifest || !currentNode) {
    return <div className="fixed inset-0 z-50 grid place-items-center bg-[#050912] text-white"><div className="text-center"><Footprints className="mx-auto h-10 w-10 animate-pulse text-[#f7ff00]" /><p className="mt-4 text-sm font-semibold">Loading source Street View points…</p></div></div>;
  }

  return (
    <div ref={shellRef} data-testid="source-streetview-viewer" className="fixed inset-0 z-50 flex flex-col overflow-hidden bg-[#04070d] text-white select-none">
      <style>{`@keyframes source-view-arrive { from { opacity:.2; filter:blur(5px); transform:scale(1.018); } to { opacity:1; filter:blur(0); transform:scale(1); } }`}</style>
      <header className="relative z-40 flex h-[68px] shrink-0 items-center justify-between border-b border-white/10 bg-[#07101f]/95 px-3 backdrop-blur-2xl sm:px-5">
        <div className="flex min-w-0 items-center gap-3">
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl bg-[#f7ff00]"><img src="/walkestate-mark.svg" alt="" className="h-6 w-6" /></span>
          <div className="min-w-0">
            <div className="flex items-center gap-2 text-[9px] font-bold uppercase tracking-[0.16em] text-[#f7ff00] sm:text-[10px]"><ShieldCheck className="h-3.5 w-3.5" /><span className="sm:hidden">Source Street View</span><span className="hidden sm:inline">Walkable source-image Street View</span></div>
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
        className="relative min-h-0 flex-1 touch-none overflow-hidden bg-black"
        onPointerDown={event => {
          dragRef.current = { x: event.clientX, y: event.clientY, panX, panY };
          event.currentTarget.setPointerCapture(event.pointerId);
        }}
        onPointerMove={event => {
          if (!dragRef.current) return;
          setPanX(clamp(dragRef.current.panX + (event.clientX - dragRef.current.x) / 16, -20, 20));
          setPanY(clamp(dragRef.current.panY + (event.clientY - dragRef.current.y) / 22, -12, 12));
        }}
        onPointerUp={event => {
          const drag = dragRef.current;
          dragRef.current = null;
          event.currentTarget.releasePointerCapture(event.pointerId);
          if (!drag) return;
          const delta = event.clientX - drag.x;
          if (Math.abs(delta) > 120 && zoom === 1) moveBy(delta < 0 ? 1 : -1);
        }}
        onPointerCancel={() => { dragRef.current = null; }}
      >
        <img src={currentNode.image} alt="" aria-hidden="true" className="pointer-events-none absolute -inset-8 h-[calc(100%+4rem)] w-[calc(100%+4rem)] scale-110 object-cover opacity-45 blur-3xl" />
        <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_center,transparent_30%,rgba(0,0,0,.52)_100%)]" />
        <div className="absolute inset-0 flex items-center justify-center overflow-hidden">
          <img
            key={currentNode.id}
            data-testid="streetview-current-frame"
            src={currentNode.image}
            alt={`${currentNode.area}, source Street View point ${currentIndex + 1} of ${manifest.nodes.length}`}
            draggable={false}
            className="h-full max-h-full w-auto max-w-full object-contain shadow-[0_0_80px_rgba(0,0,0,.6)]"
            style={{ transform: `translate3d(${panX * 0.35}%, ${panY * 0.25}%, 0) scale(${zoom})`, animation: 'source-view-arrive 200ms ease-out' }}
          />
        </div>
        <div className="pointer-events-none absolute inset-x-0 top-0 h-28 bg-gradient-to-b from-black/55 to-transparent" />
        <div className="pointer-events-none absolute inset-x-0 bottom-0 h-52 bg-gradient-to-t from-black/85 to-transparent" />

        <div className="absolute left-3 top-3 rounded-xl border border-white/10 bg-black/60 px-3 py-2 text-[10px] font-bold uppercase tracking-[0.13em] backdrop-blur-md sm:left-5 sm:top-5">
          <span className="text-[#f7ff00]">{currentNode.area}</span>
          <span className="mt-1 block font-mono text-white/55">Point {currentIndex + 1} / {manifest.nodes.length}</span>
        </div>
        <div className="absolute right-3 top-3 flex flex-col gap-2 sm:right-5 sm:top-5">
          <button type="button" onClick={() => setZoom(value => clamp(value + 0.15, 1, 1.75))} aria-label="Zoom in" className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-black/60 backdrop-blur hover:bg-black/80"><ZoomIn className="h-4 w-4" /></button>
          <button type="button" onClick={() => setZoom(value => clamp(value - 0.15, 1, 1.75))} aria-label="Zoom out" className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-black/60 backdrop-blur hover:bg-black/80"><ZoomOut className="h-4 w-4" /></button>
          <button type="button" onClick={() => { setZoom(1); setPanX(0); setPanY(0); }} aria-label="Reset view" className="grid h-10 w-10 place-items-center rounded-xl border border-white/10 bg-black/60 backdrop-blur hover:bg-black/80"><RotateCcw className="h-4 w-4" /></button>
        </div>

        <div className="absolute inset-x-3 bottom-3 mx-auto max-w-3xl rounded-2xl border border-white/10 bg-[#07101f]/88 p-3 shadow-2xl backdrop-blur-xl sm:inset-x-6 sm:bottom-5">
          <div className="flex items-center gap-3">
            <span className="w-8 font-mono text-[10px] text-white/45">01</span>
            <input data-testid="streetview-timeline" type="range" min="0" max={manifest.nodes.length - 1} step="1" value={currentIndex} onChange={event => { setCurrentIndex(Number(event.target.value)); setPanX(0); setPanY(0); }} className="h-1.5 min-w-0 flex-1 cursor-pointer accent-[#f7ff00]" aria-label="Street View path position" />
            <span className="w-8 text-right font-mono text-[10px] text-white/45">{manifest.nodes.length}</span>
          </div>
          <div className="mt-3 flex items-center justify-center gap-2 sm:gap-3">
            <button type="button" data-testid="streetview-walk-back" aria-label="Hold to walk backward" className={`flex h-12 items-center gap-2 rounded-xl border px-3 text-xs font-semibold transition sm:px-5 ${movement < 0 ? 'border-[#f7ff00] bg-[#f7ff00] text-slate-950' : 'border-white/10 bg-white/10 hover:bg-white/15'}`} onPointerDown={event => { event.stopPropagation(); event.currentTarget.setPointerCapture(event.pointerId); startMoving(-1); }} onPointerUp={event => { event.stopPropagation(); if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId); stopMoving(); }} onPointerCancel={stopMoving}><ChevronLeft className="h-4 w-4" /> Hold back</button>
            <button type="button" data-testid="streetview-autowalk" aria-label={movement > 0 ? 'Pause walk' : 'Auto-walk'} onClick={event => { event.stopPropagation(); movement > 0 ? stopMoving() : startMoving(1); }} className="grid h-14 w-14 place-items-center rounded-2xl bg-[#f7ff00] text-slate-950 shadow-[0_0_30px_rgba(247,255,0,.2)]">{movement > 0 ? <Pause className="h-5 w-5" /> : <Play className="h-5 w-5 fill-current" />}</button>
            <button type="button" data-testid="streetview-walk-forward" aria-label="Hold to walk forward" className={`flex h-12 items-center gap-2 rounded-xl border px-3 text-xs font-semibold transition sm:px-5 ${movement > 0 ? 'border-[#f7ff00] bg-[#f7ff00] text-slate-950' : 'border-white/10 bg-white/10 hover:bg-white/15'}`} onPointerDown={event => { event.stopPropagation(); event.currentTarget.setPointerCapture(event.pointerId); startMoving(1); }} onPointerUp={event => { event.stopPropagation(); if (event.currentTarget.hasPointerCapture(event.pointerId)) event.currentTarget.releasePointerCapture(event.pointerId); stopMoving(); }} onPointerCancel={stopMoving}>Hold forward <ChevronRight className="h-4 w-4" /></button>
          </div>
          <div className="mt-2 hidden justify-center gap-1.5 sm:flex">
            {areaStops.map(stop => <button key={stop.area} type="button" onClick={event => { event.stopPropagation(); setCurrentIndex(stop.index); }} className="rounded-full bg-white/5 px-2.5 py-1 text-[9px] font-semibold text-white/55 hover:bg-white/10 hover:text-white">{stop.area}</button>)}
          </div>
          <div className="mt-2 h-1 overflow-hidden rounded-full bg-white/10"><div className="h-full rounded-full bg-[#f7ff00] transition-[width] duration-300" style={{ width: `${progress}%` }} /></div>
        </div>

        {showDetails && (
          <aside className="absolute right-3 top-3 z-40 w-[min(360px,calc(100%-1.5rem))] rounded-2xl border border-white/10 bg-[#07101f]/95 p-5 shadow-2xl backdrop-blur-2xl sm:right-16 sm:top-5">
            <div className="flex items-start justify-between gap-4"><div><p className="text-[10px] font-bold uppercase tracking-[0.16em] text-[#f7ff00]">Accuracy boundary</p><h2 className="mt-1 text-base font-semibold">Source-only Street View path</h2></div><button type="button" onClick={() => setShowDetails(false)} aria-label="Close details"><X className="h-4 w-4 text-white/50" /></button></div>
            <p className="mt-3 text-xs leading-relaxed text-white/65">{manifest.disclosure}</p>
            <div className="mt-4 space-y-2 border-t border-white/10 pt-4 text-[11px] text-white/55">
              <p><strong className="text-white/80">Move:</strong> hold forward/back, use W/S, swipe, or drag the path slider.</p>
              <p><strong className="text-white/80">Look:</strong> drag and zoom within each captured view.</p>
              <p><strong className="text-white/80">Not invented:</strong> uncaptured 360° directions remain unavailable rather than being hallucinated.</p>
            </div>
          </aside>
        )}
      </div>
    </div>
  );
}
