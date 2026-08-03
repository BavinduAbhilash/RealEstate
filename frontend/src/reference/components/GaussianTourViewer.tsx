import { useCallback, useEffect, useMemo, useRef, useState } from 'react';
import {
  BadgeCheck,
  AlertTriangle,
  Compass,
  Footprints,
  Maximize2,
  MousePointer2,
  RefreshCw,
  Rotate3D,
  Sparkles,
  X
} from 'lucide-react';
import type { PropertyListing } from '../types';
import { formatLKR } from './SharedComponents';

interface GaussianTourViewerProps {
  property: PropertyListing;
  onExitTour: () => void;
}

export function GaussianTourViewer({ property, onExitTour }: GaussianTourViewerProps) {
  const stageRef = useRef<HTMLDivElement>(null);
  const iframeRef = useRef<HTMLIFrameElement>(null);
  const [viewerLoaded, setViewerLoaded] = useState(false);
  const [controlsActive, setControlsActive] = useState(false);
  const [assetState, setAssetState] = useState<'checking' | 'processing' | 'ready'>('checking');
  const failedQualityReview = property.walkTourStatus === 'quality_failed';

  const viewerUrl = useMemo(() => {
    const params = new URLSearchParams({
      content: property.walkTourModelUrl || '',
      lang: 'en',
      webgl: '',
      aa: '',
      noanim: '',
      nofx: ''
    });

    if (property.walkTourCollisionUrl) {
      params.set('collision', property.walkTourCollisionUrl);
    }

    if (property.walkTourSettingsUrl) {
      params.set('settings', property.walkTourSettingsUrl);
    }

    if (property.walkTourPosterUrl) {
      params.set('poster', property.walkTourPosterUrl);
    }

    return `/splat-viewer/index.html?${params.toString()}`;
  }, [property.walkTourCollisionUrl, property.walkTourModelUrl, property.walkTourPosterUrl, property.walkTourSettingsUrl]);

  const checkAssets = useCallback(async () => {
    const requiredAssets = [property.walkTourModelUrl, property.walkTourCollisionUrl].filter(Boolean) as string[];

    if (requiredAssets.length < 2) {
      setAssetState('processing');
      return;
    }

    try {
      const responses = await Promise.all(requiredAssets.map(assetUrl => (
        fetch(assetUrl, { method: 'HEAD', cache: 'no-store' })
      )));
      const allReady = responses.every(response => (
        response.ok && !response.headers.get('content-type')?.includes('text/html')
      ));
      setAssetState(allReady ? 'ready' : 'processing');
    } catch {
      setAssetState('processing');
    }
  }, [property.walkTourCollisionUrl, property.walkTourModelUrl]);

  useEffect(() => {
    void checkAssets();
    const timer = window.setInterval(() => void checkAssets(), 10_000);
    return () => window.clearInterval(timer);
  }, [checkAssets]);

  useEffect(() => {
    const handleViewerMessage = (event: MessageEvent) => {
      if (
        event.origin === window.location.origin
        && event.source === iframeRef.current?.contentWindow
        && event.data?.type === 'walkestate-viewer-ready'
      ) {
        setViewerLoaded(true);
      }
    };

    window.addEventListener('message', handleViewerMessage);
    return () => window.removeEventListener('message', handleViewerMessage);
  }, []);

  const enterFullscreen = () => {
    stageRef.current?.requestFullscreen?.();
  };

  const activateWalkControls = () => {
    const viewerWindow = iframeRef.current?.contentWindow;
    setControlsActive(true);
    viewerWindow?.postMessage({ type: 'walkestate-enter-walk' }, window.location.origin);
    viewerWindow?.focus();
  };

  return (
    <div className="walk-tour fixed inset-0 z-50 flex flex-col overflow-hidden bg-[#050b15] text-white select-none">
      <header className="relative z-20 flex h-[68px] shrink-0 items-center justify-between border-b border-white/10 bg-[#07101f]/95 px-4 backdrop-blur-xl sm:px-6">
        <div className="flex min-w-0 items-center gap-3">
          <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-2xl bg-[#f7ff00] shadow-[0_0_32px_rgba(247,255,0,.18)]">
            <img src="/walkestate-mark.svg" alt="" className="h-6 w-6" />
          </span>
          <div className="min-w-0">
            <div className="flex items-center gap-2 text-[10px] font-bold uppercase tracking-[0.16em] text-[#c7d0dc]">
              <span className="text-[#f7ff00]">
                {assetState === 'ready'
                  ? failedQualityReview ? 'Comparison scan · not publishable' : 'Live 3D walkthrough'
                  : 'Preparing 3D walkthrough'}
              </span>
              <span className="hidden items-center gap-1 sm:flex">
                <BadgeCheck className="h-3 w-3" />
                {assetState === 'ready'
                  ? failedQualityReview ? 'Failed quality review' : 'Video reconstructed'
                  : 'Model processing'}
              </span>
            </div>
            <h1 className="truncate text-sm font-semibold sm:text-base">{property.title}</h1>
          </div>
        </div>

        <div className="flex shrink-0 items-center gap-2">
          <div className="mr-2 hidden text-right md:block">
            <div className="text-[9px] font-bold uppercase tracking-[0.15em] text-white/45">Listed price</div>
            <div className="text-sm font-semibold text-[#f7ff00]">{formatLKR(property.priceLKR)}</div>
          </div>
          <button
            type="button"
            onClick={enterFullscreen}
            aria-label="Open 3D tour full screen"
            className="flex h-10 w-10 items-center justify-center rounded-xl border border-white/10 bg-white/5 text-white transition hover:bg-white/10"
          >
            <Maximize2 className="h-4 w-4" />
          </button>
          <button
            type="button"
            onClick={onExitTour}
            aria-label="Exit Walkthrough"
            className="flex h-10 items-center gap-2 rounded-xl border border-white/10 bg-white/5 px-3 text-xs font-semibold text-white transition hover:bg-white/10"
          >
            <X className="h-4 w-4" />
            <span className="hidden sm:inline">Exit tour</span>
          </button>
        </div>
      </header>

      <div ref={stageRef} className="relative min-h-0 flex-1 overflow-hidden bg-[#02050a]">
        {assetState === 'ready' && failedQualityReview && (
          <div className="pointer-events-none absolute inset-x-3 top-3 z-30 flex justify-center sm:inset-x-20">
            <div className="flex max-w-2xl items-start gap-2 rounded-xl border border-amber-300/30 bg-amber-300/95 px-3 py-2 text-xs font-semibold text-[#07101f] shadow-2xl">
              <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0" />
              <span>{property.walkTourQualityNote || 'This reconstruction is incomplete and available only for technical comparison.'}</span>
            </div>
          </div>
        )}
        {assetState !== 'ready' ? (
          <div className="absolute inset-0 z-20 flex items-center justify-center overflow-hidden bg-[#050b15] px-5">
            {property.walkTourPosterUrl && (
              <img
                src={property.walkTourPosterUrl}
                alt=""
                className="absolute inset-0 h-full w-full scale-105 object-cover opacity-25 blur-sm"
              />
            )}
            <div className="absolute inset-0 bg-[#050b15]/70" />
            <div className="relative max-w-md rounded-3xl border border-white/10 bg-[#07101f]/90 p-7 text-center shadow-2xl backdrop-blur-2xl sm:p-9">
              <div className="relative mx-auto flex h-20 w-20 items-center justify-center">
                <span className="absolute inset-0 animate-ping rounded-full bg-[#f7ff00]/10" />
                <span className="absolute inset-2 animate-spin rounded-full border border-[#f7ff00]/25 border-t-[#f7ff00]" />
                <img src="/walkestate-mark.svg" alt="WalkEstate" className="relative h-8 w-8" />
              </div>
              <div className="mt-4 inline-flex items-center gap-2 rounded-full border border-amber-300/15 bg-amber-300/10 px-3 py-1 text-[10px] font-bold uppercase tracking-[0.16em] text-amber-200">
                <span className="h-1.5 w-1.5 animate-pulse rounded-full bg-amber-300" /> 3D scan processing
              </div>
              <h2 className="mt-4 text-xl font-semibold">Your walkable model is still being built</h2>
              <p className="mt-2 text-sm leading-6 text-white/55">
                The video is safely uploaded. Walk mode will unlock only after both the visual reconstruction and collision mesh are ready.
              </p>
              <button
                type="button"
                onClick={() => void checkAssets()}
                className="mt-6 inline-flex items-center gap-2 rounded-xl bg-[#f7ff00] px-4 py-2.5 text-xs font-bold text-[#07101f] transition hover:bg-white"
              >
                <RefreshCw className={`h-3.5 w-3.5 ${assetState === 'checking' ? 'animate-spin' : ''}`} />
                Check again
              </button>
            </div>
          </div>
        ) : !viewerLoaded ? (
          <div className="absolute inset-0 z-10 flex items-center justify-center bg-[#050b15]">
            <div className="flex flex-col items-center gap-4 text-center">
              <div className="relative flex h-20 w-20 items-center justify-center">
                <span className="absolute inset-0 animate-ping rounded-full bg-[#f7ff00]/10" />
                <span className="absolute inset-2 animate-spin rounded-full border border-[#f7ff00]/25 border-t-[#f7ff00]" />
                <img src="/walkestate-mark.svg" alt="WalkEstate" className="relative h-8 w-8" />
              </div>
              <div>
                <p className="text-sm font-semibold">Loading your walkable home</p>
                <p className="mt-1 text-xs text-white/45">Streaming the high-detail spatial model</p>
              </div>
            </div>
          </div>
        ) : null}

        {assetState === 'ready' && (
          <iframe
            ref={iframeRef}
            src={viewerUrl}
            title={`3D walkthrough of ${property.title}`}
            allow="fullscreen; xr-spatial-tracking"
            allowFullScreen
            className="absolute inset-0 h-full w-full border-0"
          />
        )}

        {assetState === 'ready' && viewerLoaded && !controlsActive && (
          <div className="pointer-events-none absolute inset-0 z-20 flex items-center justify-center px-4">
            <button
              type="button"
              onClick={activateWalkControls}
              className="pointer-events-auto flex items-center gap-3 rounded-2xl border border-white/15 bg-[#07101f]/90 px-5 py-3.5 text-sm font-bold text-white shadow-2xl backdrop-blur-xl transition hover:scale-[1.02] hover:border-[#f7ff00]/50"
            >
              <span className="flex h-9 w-9 items-center justify-center rounded-xl bg-[#f7ff00] text-[#07101f]">
                <Footprints className="h-5 w-5" />
              </span>
              <span className="text-left">
                Start walking
                <span className="mt-0.5 block text-[10px] font-medium uppercase tracking-[0.12em] text-white/50">
                  Click once, then use WASD
                </span>
              </span>
            </button>
          </div>
        )}

        {assetState === 'ready' && <div className="pointer-events-none absolute left-3 top-3 z-10 hidden rounded-2xl border border-white/10 bg-[#07101f]/80 p-3 shadow-2xl backdrop-blur-xl lg:block">
          <div className="flex items-center gap-2 text-[10px] font-bold uppercase tracking-[0.15em] text-[#f7ff00]">
            {failedQualityReview ? <AlertTriangle className="h-3.5 w-3.5" /> : <Sparkles className="h-3.5 w-3.5" />}
            {failedQualityReview ? 'Failed comparison scan' : 'WalkEstate spatial tour'}
          </div>
          <div className="mt-2 flex items-center gap-2 text-xs text-white/70">
            <span className="h-2 w-2 animate-pulse rounded-full bg-emerald-400" />
            {failedQualityReview ? 'Incomplete reconstruction' : 'High-detail Gaussian splat'}
          </div>
        </div>}

        {assetState === 'ready' && <div className="pointer-events-none absolute inset-x-0 bottom-4 z-10 flex justify-center px-3">
          <div className="flex max-w-full items-center gap-1 rounded-2xl border border-white/10 bg-[#07101f]/85 p-1.5 shadow-2xl backdrop-blur-xl sm:gap-2">
            <div className="flex items-center gap-2 rounded-xl px-2.5 py-2 text-[10px] text-white/70 sm:text-xs">
              <Footprints className="h-4 w-4 text-[#f7ff00]" /> Walk mode is on
            </div>
            <div className="h-5 w-px bg-white/10" />
            <div className="flex items-center gap-2 rounded-xl px-2.5 py-2 text-[10px] text-white/70 sm:text-xs">
              <MousePointer2 className="h-4 w-4 text-[#f7ff00]" /> Tap floor or use WASD
            </div>
            <div className="hidden h-5 w-px bg-white/10 sm:block" />
            <div className="hidden items-center gap-2 rounded-xl px-2.5 py-2 text-xs text-white/70 sm:flex">
              <Rotate3D className="h-4 w-4 text-[#f7ff00]" /> Drag to look around
            </div>
          </div>
        </div>}

        {assetState === 'ready' && <div className="pointer-events-none absolute right-3 top-3 z-10 hidden items-center gap-2 rounded-full border border-white/10 bg-[#07101f]/80 px-3 py-2 text-[10px] font-bold uppercase tracking-[0.14em] text-white/60 sm:flex">
          <Compass className="h-3.5 w-3.5 text-[#f7ff00]" /> Interactive 3D
        </div>}
      </div>
    </div>
  );
}
