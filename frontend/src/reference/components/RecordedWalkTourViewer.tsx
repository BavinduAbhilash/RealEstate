import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  ChevronLeft,
  ChevronRight,
  Compass,
  Eye,
  Footprints,
  Info,
  Map,
  Maximize2,
  Minimize2,
  Pause,
  Play,
  RotateCcw,
  ScanLine,
  ShieldCheck,
  Video,
  X,
  ZoomIn,
  ZoomOut
} from 'lucide-react';
import type { PropertyListing } from '../types';
import { formatLKR } from './SharedComponents';

interface RecordedTourNode {
  id: string;
  image: string;
  area: string;
  capturedAtSeconds: number;
  previous: string | null;
  next: string | null;
  map: { x: number; y: number };
}

interface RecordedTourManifest {
  version: number;
  title: string;
  mode: 'recorded-viewpoints';
  viewpointCount: number;
  durationSeconds: number;
  autoplayVideo: string;
  cover: string;
  disclosure: string;
  privacy: {
    embeddedLocationRemoved: boolean;
    exactAddressExposed: boolean;
    audioRemoved: boolean;
  };
  areas: string[];
  nodes: RecordedTourNode[];
}

interface RecordedWalkTourViewerProps {
  property: PropertyListing;
  onExitTour: () => void;
}

const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value));

export function RecordedWalkTourViewer({ property, onExitTour }: RecordedWalkTourViewerProps) {
  const shellRef = useRef<HTMLDivElement>(null);
  const dragRef = useRef<{ x: number; y: number; panX: number; panY: number } | null>(null);
  const [manifest, setManifest] = useState<RecordedTourManifest | null>(null);
  const [loadError, setLoadError] = useState('');
  const [currentIndex, setCurrentIndex] = useState(0);
  const [panX, setPanX] = useState(0);
  const [panY, setPanY] = useState(0);
  const [zoom, setZoom] = useState(1);
  const [autoWalking, setAutoWalking] = useState(false);
  const [showGuide, setShowGuide] = useState(true);
  const [showVideo, setShowVideo] = useState(false);
  const [showDetails, setShowDetails] = useState(false);
  const [isFullscreen, setIsFullscreen] = useState(false);

  useEffect(() => {
    const controller = new AbortController();
    const loadManifest = async () => {
      try {
        const response = await fetch(property.walkTourManifestUrl || '', {
          signal: controller.signal,
          cache: 'no-store'
        });
        if (!response.ok) {
          throw new Error(`Tour manifest returned ${response.status}`);
        }
        const data = await response.json() as RecordedTourManifest;
        if (data.mode !== 'recorded-viewpoints' || !data.nodes.length) {
          throw new Error('Tour manifest has no recorded viewpoints');
        }
        setManifest(data);
      } catch (error) {
        if (!controller.signal.aborted) {
          setLoadError(error instanceof Error ? error.message : 'Unable to load the walkthrough');
        }
      }
    };

    void loadManifest();
    return () => controller.abort();
  }, [property.walkTourManifestUrl]);

  const currentNode = manifest?.nodes[currentIndex];
  const progress = manifest ? ((currentIndex + 1) / manifest.nodes.length) * 100 : 0;
  const mapLine = useMemo(
    () => manifest?.nodes.map(node => `${node.map.x},${node.map.y}`).join(' ') || '',
    [manifest]
  );

  const moveTo = useCallback((index: number) => {
    if (!manifest) return;
    setCurrentIndex(clamp(index, 0, manifest.nodes.length - 1));
    setPanX(0);
    setPanY(0);
  }, [manifest]);

  const stepForward = useCallback(() => moveTo(currentIndex + 1), [currentIndex, moveTo]);
  const stepBack = useCallback(() => moveTo(currentIndex - 1), [currentIndex, moveTo]);

  useEffect(() => {
    if (!manifest || !autoWalking) return;
    const timer = window.setInterval(() => {
      setCurrentIndex(index => {
        if (index >= manifest.nodes.length - 1) {
          setAutoWalking(false);
          return index;
        }
        return index + 1;
      });
      setPanX(0);
      setPanY(0);
    }, 1450);
    return () => window.clearInterval(timer);
  }, [autoWalking, manifest]);

  useEffect(() => {
    if (!manifest || !currentNode) return;
    const neighbourIndexes = [currentIndex - 1, currentIndex + 1]
      .filter(index => index >= 0 && index < manifest.nodes.length);
    neighbourIndexes.forEach(index => {
      const image = new Image();
      image.src = manifest.nodes[index].image;
    });
  }, [currentIndex, currentNode, manifest]);

  useEffect(() => {
    const handleKeyDown = (event: KeyboardEvent) => {
      if (showGuide || showVideo) return;
      if (event.key === 'ArrowUp' || event.key.toLowerCase() === 'w') {
        event.preventDefault();
        stepForward();
      } else if (event.key === 'ArrowDown' || event.key.toLowerCase() === 's') {
        event.preventDefault();
        stepBack();
      } else if (event.key === 'ArrowLeft' || event.key.toLowerCase() === 'a') {
        setPanX(value => clamp(value - 4, -18, 18));
      } else if (event.key === 'ArrowRight' || event.key.toLowerCase() === 'd') {
        setPanX(value => clamp(value + 4, -18, 18));
      } else if (event.key === 'Escape') {
        setShowDetails(false);
      }
    };

    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, [showGuide, showVideo, stepBack, stepForward]);

  useEffect(() => {
    const handleFullscreen = () => setIsFullscreen(document.fullscreenElement === shellRef.current);
    document.addEventListener('fullscreenchange', handleFullscreen);
    return () => document.removeEventListener('fullscreenchange', handleFullscreen);
  }, []);

  const toggleFullscreen = async () => {
    if (document.fullscreenElement) {
      await document.exitFullscreen();
    } else {
      await shellRef.current?.requestFullscreen?.();
    }
  };

  const handlePointerDown = (event: React.PointerEvent<HTMLDivElement>) => {
    dragRef.current = { x: event.clientX, y: event.clientY, panX, panY };
    event.currentTarget.setPointerCapture(event.pointerId);
  };

  const handlePointerMove = (event: React.PointerEvent<HTMLDivElement>) => {
    if (!dragRef.current) return;
    const deltaX = event.clientX - dragRef.current.x;
    const deltaY = event.clientY - dragRef.current.y;
    setPanX(clamp(dragRef.current.panX + deltaX / 18, -18, 18));
    setPanY(clamp(dragRef.current.panY + deltaY / 24, -10, 10));
  };

  const handlePointerUp = (event: React.PointerEvent<HTMLDivElement>) => {
    const drag = dragRef.current;
    dragRef.current = null;
    event.currentTarget.releasePointerCapture(event.pointerId);
    if (!drag) return;
    const deltaX = event.clientX - drag.x;
    if (Math.abs(deltaX) > 110) {
      if (deltaX < 0) stepForward();
      else stepBack();
    }
  };

  if (loadError) {
    return (
      <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#050912] px-5 text-white">
        <div className="max-w-md rounded-3xl border border-rose-300/20 bg-white/5 p-8 text-center">
          <Info className="mx-auto h-8 w-8 text-rose-300" />
          <h1 className="mt-4 text-xl font-semibold">The recorded walkthrough could not load</h1>
          <p className="mt-2 text-sm text-white/55">{loadError}</p>
          <button type="button" onClick={onExitTour} className="mt-6 rounded-xl bg-white px-4 py-2 text-sm font-bold text-slate-950">
            Return to listing
          </button>
        </div>
      </div>
    );
  }

  if (!manifest || !currentNode) {
    return (
      <div className="fixed inset-0 z-50 flex items-center justify-center bg-[#050912] text-white">
        <div className="text-center">
          <ScanLine className="mx-auto h-10 w-10 animate-pulse text-[#f7ff00]" />
          <p className="mt-4 text-sm font-semibold">Loading 24 recorded viewpoints…</p>
          <p className="mt-1 text-xs text-white/45">Preparing the source-faithful walk path</p>
        </div>
      </div>
    );
  }

  return (
    <div ref={shellRef} data-testid="tour-recorded-viewer" className="fixed inset-0 z-50 flex flex-col overflow-hidden bg-[#04070d] text-white select-none">
      <header className="relative z-40 flex h-[68px] shrink-0 items-center justify-between border-b border-white/10 bg-[#07101f]/95 px-3 backdrop-blur-2xl sm:px-5">
        <div className="flex min-w-0 items-center gap-3">
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl bg-[#f7ff00] shadow-[0_0_28px_rgba(247,255,0,.16)]">
            <img src="/walkestate-mark.svg" alt="" className="h-6 w-6" />
          </span>
          <div className="min-w-0">
            <div className="flex items-center gap-2 text-[9px] font-bold uppercase tracking-[0.16em] text-[#f7ff00] sm:text-[10px]">
              <ShieldCheck className="h-3.5 w-3.5" /> Source-video walkthrough
              <span className="hidden rounded-full bg-emerald-400/15 px-2 py-0.5 text-emerald-300 sm:inline">Location metadata removed</span>
            </div>
            <h1 className="truncate text-sm font-semibold sm:text-base">{property.title}</h1>
          </div>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <div className="mr-2 hidden text-right md:block">
            <div className="text-[9px] font-bold uppercase tracking-[0.15em] text-white/40">Listing</div>
            <div className="text-sm font-semibold text-[#f7ff00]">{formatLKR(property.priceLKR)}</div>
          </div>
          <button type="button" onClick={() => setShowDetails(value => !value)} aria-label="Show tour details" className="flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 bg-white/5 hover:bg-white/10">
            <Info className="h-4 w-4" />
          </button>
          <button type="button" onClick={() => void toggleFullscreen()} aria-label={isFullscreen ? 'Exit full screen' : 'Open full screen'} className="flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 bg-white/5 hover:bg-white/10">
            {isFullscreen ? <Minimize2 className="h-4 w-4" /> : <Maximize2 className="h-4 w-4" />}
          </button>
          <button type="button" onClick={onExitTour} aria-label="Exit walkthrough" className="flex h-10 items-center gap-2 rounded-xl border border-white/10 bg-white/5 px-3 text-xs font-semibold hover:bg-white/10">
            <X className="h-4 w-4" /><span className="hidden sm:inline">Exit tour</span>
          </button>
        </div>
      </header>

      <div
        className="relative min-h-0 flex-1 touch-none overflow-hidden bg-black cursor-grab active:cursor-grabbing"
        onPointerDown={handlePointerDown}
        onPointerMove={handlePointerMove}
        onPointerUp={handlePointerUp}
        onPointerCancel={() => { dragRef.current = null; }}
      >
        <img key={`backdrop-${currentNode.id}`} src={currentNode.image} alt="" aria-hidden="true" className="pointer-events-none absolute -inset-10 h-[calc(100%+5rem)] w-[calc(100%+5rem)] scale-110 object-cover opacity-60 blur-2xl" />
        <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_center,transparent_25%,rgba(2,5,10,.45)_100%)]" />

        <div className="absolute inset-0 flex items-center justify-center overflow-hidden">
          <img
            key={currentNode.id}
            data-testid="tour-current-frame"
            src={currentNode.image}
            alt={`${currentNode.area}, recorded viewpoint ${currentIndex + 1} of ${manifest.nodes.length}`}
            draggable={false}
            className="h-full max-h-full w-auto max-w-full object-contain shadow-[0_0_80px_rgba(0,0,0,.55)] transition-transform duration-150 ease-out"
            style={{ transform: `translate3d(${panX * 0.35}%, ${panY * 0.25}%, 0) scale(${zoom})` }}
          />
        </div>

        <div className="pointer-events-none absolute inset-x-0 top-0 h-32 bg-gradient-to-b from-black/45 to-transparent" />
        <div className="pointer-events-none absolute inset-x-0 bottom-0 h-52 bg-gradient-to-t from-black/70 to-transparent" />

        <div className="absolute left-3 top-3 z-20 flex items-center gap-2 rounded-full border border-white/10 bg-[#07101f]/75 px-3 py-2 text-[10px] font-bold uppercase tracking-[0.14em] text-white/75 backdrop-blur-xl sm:left-5 sm:top-5">
          <Compass className="h-3.5 w-3.5 text-[#f7ff00]" />
          <span>{currentNode.area}</span>
          <span className="text-white/35">·</span>
          <span className="font-mono text-[#f7ff00]">{currentIndex + 1}/{manifest.nodes.length}</span>
        </div>

        <div className="absolute right-3 top-16 z-20 flex flex-col gap-2 sm:right-5 sm:top-20">
          <button type="button" onClick={() => setZoom(value => clamp(value + 0.15, 1, 1.75))} aria-label="Zoom in" className="flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 bg-[#07101f]/75 shadow-xl backdrop-blur-xl hover:bg-[#12213a]">
            <ZoomIn className="h-4 w-4" />
          </button>
          <button type="button" onClick={() => setZoom(value => clamp(value - 0.15, 1, 1.75))} aria-label="Zoom out" className="flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 bg-[#07101f]/75 shadow-xl backdrop-blur-xl hover:bg-[#12213a]">
            <ZoomOut className="h-4 w-4" />
          </button>
          <button type="button" onClick={() => { setZoom(1); setPanX(0); setPanY(0); }} aria-label="Reset view" className="flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 bg-[#07101f]/75 shadow-xl backdrop-blur-xl hover:bg-[#12213a]">
            <RotateCcw className="h-4 w-4" />
          </button>
        </div>

        {currentIndex > 0 && (
          <button type="button" data-testid="tour-step-back" onClick={stepBack} className="absolute bottom-24 left-[calc(50%-108px)] z-20 flex h-12 w-12 items-center justify-center rounded-full border border-white/20 bg-[#07101f]/85 shadow-2xl backdrop-blur-xl transition hover:scale-105 hover:border-[#f7ff00]/70" aria-label="Step backward">
            <ChevronLeft className="h-5 w-5" />
          </button>
        )}

        {currentIndex < manifest.nodes.length - 1 && (
          <button type="button" data-testid="tour-step-forward" onClick={stepForward} className="absolute bottom-20 left-1/2 z-20 flex -translate-x-1/2 flex-col items-center gap-1 text-[9px] font-bold uppercase tracking-[0.14em] text-white drop-shadow-2xl" aria-label={`Walk forward to ${manifest.nodes[currentIndex + 1].area}`}>
            <span className="flex h-16 w-16 items-center justify-center rounded-full border-2 border-[#f7ff00]/80 bg-[#07101f]/85 shadow-[0_0_40px_rgba(247,255,0,.2)] backdrop-blur-xl transition hover:scale-110 hover:bg-[#f7ff00] hover:text-[#07101f]">
              <Footprints className="h-7 w-7" />
            </span>
            Walk forward
          </button>
        )}

        <div className="absolute inset-x-3 bottom-3 z-20 flex items-end justify-between gap-3 sm:inset-x-5">
          <div className="hidden w-[250px] rounded-2xl border border-white/10 bg-[#07101f]/80 p-3 shadow-2xl backdrop-blur-xl lg:block" data-testid="tour-map">
            <div className="mb-2 flex items-center justify-between text-[9px] font-bold uppercase tracking-[0.14em] text-white/55">
              <span className="flex items-center gap-1.5"><Map className="h-3.5 w-3.5 text-[#f7ff00]" /> Capture path</span>
              <span>Not to scale</span>
            </div>
            <div className="relative h-24 overflow-hidden rounded-xl bg-white/[0.04]">
              <svg viewBox="0 0 100 100" className="absolute inset-0 h-full w-full" aria-hidden="true">
                <polyline points={mapLine} fill="none" stroke="rgba(255,255,255,.18)" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" />
                <polyline points={manifest.nodes.slice(0, currentIndex + 1).map(node => `${node.map.x},${node.map.y}`).join(' ')} fill="none" stroke="#f7ff00" strokeWidth="2.2" strokeLinecap="round" strokeLinejoin="round" />
              </svg>
              {manifest.nodes.map((node, index) => (
                <button
                  key={node.id}
                  type="button"
                  onClick={() => moveTo(index)}
                  aria-label={`Go to viewpoint ${index + 1}, ${node.area}`}
                  className={`absolute h-2.5 w-2.5 -translate-x-1/2 -translate-y-1/2 rounded-full border transition hover:scale-150 ${index === currentIndex ? 'z-10 border-[#07101f] bg-[#f7ff00] shadow-[0_0_12px_#f7ff00]' : index < currentIndex ? 'border-[#f7ff00] bg-[#f7ff00]/60' : 'border-white/45 bg-[#07101f]'}`}
                  style={{ left: `${node.map.x}%`, top: `${node.map.y}%` }}
                />
              ))}
            </div>
          </div>

          <div className="mx-auto flex items-center gap-1.5 rounded-2xl border border-white/10 bg-[#07101f]/85 p-1.5 shadow-2xl backdrop-blur-xl">
            <button type="button" data-testid="tour-autowalk" onClick={() => setAutoWalking(value => !value)} className="flex h-10 items-center gap-2 rounded-xl px-3 text-xs font-semibold hover:bg-white/10">
              {autoWalking ? <Pause className="h-4 w-4 text-[#f7ff00]" /> : <Play className="h-4 w-4 text-[#f7ff00]" />}
              <span className="hidden sm:inline">{autoWalking ? 'Pause walk' : 'Auto-walk'}</span>
            </button>
            <div className="h-6 w-px bg-white/10" />
            <button type="button" onClick={() => setShowVideo(true)} className="flex h-10 items-center gap-2 rounded-xl px-3 text-xs font-semibold hover:bg-white/10">
              <Video className="h-4 w-4 text-[#f7ff00]" /><span className="hidden sm:inline">Original route</span>
            </button>
            <div className="hidden h-6 w-px bg-white/10 sm:block" />
            <span className="hidden items-center gap-2 px-3 text-[10px] text-white/55 sm:flex"><Eye className="h-4 w-4 text-[#f7ff00]" /> Drag to look · W/S to walk</span>
          </div>

          <div className="hidden w-[250px] rounded-2xl border border-white/10 bg-[#07101f]/80 p-3 shadow-2xl backdrop-blur-xl lg:block">
            <div className="flex items-center justify-between text-[9px] font-bold uppercase tracking-[0.14em] text-white/45">
              <span>Recorded position</span><span>{Math.round(progress)}%</span>
            </div>
            <div className="mt-2 h-1.5 overflow-hidden rounded-full bg-white/10"><div className="h-full rounded-full bg-[#f7ff00] transition-[width] duration-300" style={{ width: `${progress}%` }} /></div>
            <div className="mt-2 flex items-center justify-between text-xs"><span>{currentNode.area}</span><span className="font-mono text-white/50">{currentNode.capturedAtSeconds.toFixed(1)}s</span></div>
          </div>
        </div>

        {showGuide && (
          <div className="absolute inset-0 z-30 flex items-center justify-center bg-[#02050b]/65 px-4 backdrop-blur-sm">
            <div className="w-full max-w-md rounded-3xl border border-white/15 bg-[#07101f]/95 p-6 text-center shadow-[0_30px_100px_rgba(0,0,0,.65)] sm:p-8">
              <span className="mx-auto flex h-16 w-16 items-center justify-center rounded-2xl bg-[#f7ff00] text-[#07101f] shadow-[0_0_40px_rgba(247,255,0,.18)]"><Footprints className="h-8 w-8" /></span>
              <p className="mt-5 text-[10px] font-bold uppercase tracking-[0.18em] text-[#f7ff00]">24 source-video viewpoints</p>
              <h2 className="mt-2 text-2xl font-semibold">Walk through the recorded home</h2>
              <p className="mt-3 text-sm leading-6 text-white/55">Tap the floor marker or use W/S to move. Drag to inspect each view, pinch or use zoom controls, and open the capture map at any point.</p>
              <button type="button" onClick={() => setShowGuide(false)} className="mt-6 flex w-full items-center justify-center gap-2 rounded-xl bg-[#f7ff00] px-4 py-3 text-sm font-bold text-[#07101f] transition hover:bg-white">
                <Footprints className="h-4 w-4" /> Begin walkthrough
              </button>
              <button type="button" onClick={() => setShowVideo(true)} className="mt-2 flex w-full items-center justify-center gap-2 rounded-xl border border-white/10 px-4 py-3 text-sm font-semibold text-white/75 hover:bg-white/5">
                <Play className="h-4 w-4" /> Watch the 35-second guided route
              </button>
              <p className="mt-4 text-[10px] leading-5 text-white/35">Exact address and embedded GPS were removed. Navigation imagery is restored directly from the supplied video.</p>
            </div>
          </div>
        )}

        {showDetails && (
          <aside className="absolute right-3 top-16 z-30 w-[min(360px,calc(100%-1.5rem))] rounded-3xl border border-white/15 bg-[#07101f]/95 p-5 shadow-2xl backdrop-blur-2xl sm:right-5 sm:top-20">
            <button type="button" onClick={() => setShowDetails(false)} aria-label="Close tour details" className="absolute right-3 top-3 flex h-8 w-8 items-center justify-center rounded-lg bg-white/5 hover:bg-white/10"><X className="h-4 w-4" /></button>
            <div className="flex items-center gap-2 text-[10px] font-bold uppercase tracking-[0.16em] text-[#f7ff00]"><ShieldCheck className="h-4 w-4" /> Visual provenance</div>
            <h2 className="mt-3 text-lg font-semibold">What is original and what is completed</h2>
            <p className="mt-2 text-xs leading-5 text-white/55">{manifest.disclosure}</p>
            <ul className="mt-4 space-y-2 text-xs text-white/70">
              <li className="flex items-start gap-2"><span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-400" /> All 24 walk nodes are restored frames from the supplied recording.</li>
              <li className="flex items-start gap-2"><span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-400" /> Missing wide-screen edges are completed only on the listing cover.</li>
              <li className="flex items-start gap-2"><span className="mt-1 h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-400" /> The floor path is illustrative, not a survey or measured floor plan.</li>
            </ul>
          </aside>
        )}

        {showVideo && (
          <div className="absolute inset-0 z-50 flex items-center justify-center bg-black/90 p-3 sm:p-8">
            <div className="relative flex h-full w-full max-w-5xl items-center justify-center overflow-hidden rounded-3xl border border-white/10 bg-black">
              <video src={manifest.autoplayVideo} poster={manifest.cover} controls autoPlay playsInline className="h-full max-h-full w-full object-contain" aria-label="Guided recording of the home" />
              <button type="button" onClick={() => setShowVideo(false)} aria-label="Close guided video" className="absolute right-3 top-3 flex h-10 w-10 items-center justify-center rounded-xl border border-white/15 bg-black/65 backdrop-blur-xl hover:bg-black"><X className="h-5 w-5" /></button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}
