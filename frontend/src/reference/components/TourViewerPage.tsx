import React, { useState, useEffect } from 'react';
import { 
  X, Compass, Map, Info, MessageSquare, ArrowUp, ArrowDown, ArrowLeft, ArrowRight,
  Phone, Check, Sparkles, HelpCircle, ChevronRight, Play, Layers
} from 'lucide-react';
import { PropertyListing, AppLanguage } from '../types';
import { formatLKR, WhatsAppButton } from './SharedComponents';
import { GaussianTourViewer } from './GaussianTourViewer';
import { RecordedWalkTourViewer } from './RecordedWalkTourViewer';

interface TourViewerPageProps {
  currentLang: AppLanguage;
  property: PropertyListing;
  onExitTour: () => void;
}

interface RoomNode {
  id: string;
  name: string;
  imageUrl: string;
  description: string;
  hotspots: {
    id: string;
    label: string;
    description: string;
    x: number; // percentage from left
    y: number; // percentage from top
  }[];
  paths: {
    targetRoomId: string;
    label: string;
    x: number; // positioning for walking node
    y: number;
    angle: 'forward' | 'back' | 'left' | 'right';
  }[];
}

export const TourViewerPage: React.FC<TourViewerPageProps> = ({
  currentLang,
  property,
  onExitTour
}) => {
  if (property.walkTourManifestUrl) {
    return <RecordedWalkTourViewer property={property} onExitTour={onExitTour} />;
  }

  if (property.walkTourModelUrl) {
    return <GaussianTourViewer property={property} onExitTour={onExitTour} />;
  }

  // Let's establish room traversal mock structure
  const rooms: RoomNode[] = [
    {
      id: 'entrance',
      name: 'Main Entrance & Verandah',
      imageUrl: 'https://images.unsplash.com/photo-1600585154340-be6161a56a0c?auto=format&fit=crop&w=1200&q=80',
      description: 'The elegant welcoming porch featuring traditional clay pillars and hand-laid terracotta tiling.',
      hotspots: [
        { id: 'h-ent-1', label: 'Solid Teak Main Door', description: 'Handcrafted 8-foot jackwood paneling with brass safe mortise locks.', x: 45, y: 55 },
        { id: 'h-ent-2', label: 'CCTV Dome Camera', description: 'Full HD 24/7 solar back-up night vision dome tracker.', x: 15, y: 15 }
      ],
      paths: [
        { targetRoomId: 'living', label: 'Walk into Living Room', x: 50, y: 75, angle: 'forward' },
        { targetRoomId: 'garden', label: 'Step down to Garden', x: 80, y: 80, angle: 'right' }
      ]
    },
    {
      id: 'living',
      name: 'Spacious Co-living Area',
      imageUrl: 'https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1200&q=80',
      description: 'Voluminous double-height hall decorated with skylights and beautiful terrazzo tiles.',
      hotspots: [
        { id: 'h-liv-1', label: 'Eco AC Unit', description: 'Daikin Inverter 18,000 BTU unit with smart climate energy saving mode.', x: 75, y: 22 },
        { id: 'h-liv-2', label: 'Indoor Courtyard Vent', description: 'Open-air rainwater harvest drain matching traditional grid values.', x: 28, y: 70 }
      ],
      paths: [
        { targetRoomId: 'entrance', label: 'Go back to Verandah', x: 50, y: 92, angle: 'back' },
        { targetRoomId: 'kitchen', label: 'Enter Kitchen Area', x: 70, y: 65, angle: 'right' },
        { targetRoomId: 'bedroom1', label: 'Inspect Master Bedroom', x: 25, y: 60, angle: 'left' }
      ]
    },
    {
      id: 'kitchen',
      name: 'Modern Fitted Kitchen',
      imageUrl: 'https://images.unsplash.com/photo-1556911220-e15b29be8c8f?auto=format&fit=crop&w=1200&q=80',
      description: 'Fully integrated quartz counter kitchen matching European modular standards.',
      hotspots: [
        { id: 'h-kit-1', label: 'Quartz Stone Countertop', description: 'Scratch-resistant grey engineered quartz that tolerates severe oil/acids.', x: 50, y: 62 },
        { id: 'h-kit-2', label: 'LP Gas Safety Valve', description: 'Under-counter automatic leakage shut-off connected to warning siren alerts.', x: 82, y: 75 }
      ],
      paths: [
        { targetRoomId: 'living', label: 'Return to Living Room', x: 15, y: 75, angle: 'left' },
        { targetRoomId: 'balcony', label: 'Step out to Balcony', x: 78, y: 60, angle: 'forward' }
      ]
    },
    {
      id: 'bedroom1',
      name: 'Master Bedroom',
      imageUrl: 'https://images.unsplash.com/photo-1616486338812-3dadae4b4ace?auto=format&fit=crop&w=1200&q=80',
      description: 'A cozy sanctuary featuring direct ventilation window grids and teak timber base structures.',
      hotspots: [
        { id: 'h-bed-1', label: 'Acoustic Double Glazed Glass', description: 'Zero high street noise decibel transfer, thick dual-pane frames.', x: 80, y: 40 },
        { id: 'h-bed-2', label: 'Teak Wall Wardrobes', description: 'Floor to ceiling matching storage compartments.', x: 30, y: 35 }
      ],
      paths: [
        { targetRoomId: 'living', label: 'Go to Living Room', x: 50, y: 90, angle: 'back' },
        { targetRoomId: 'bathroom', label: 'Enter Attached Bathroom', x: 75, y: 70, angle: 'right' }
      ]
    },
    {
      id: 'bathroom',
      name: 'Attached Deluxe Bathroom',
      imageUrl: 'https://images.unsplash.com/photo-1584622650111-993a426fbf0a?auto=format&fit=crop&w=1200&q=80',
      description: 'Premium sanitary fittings featuring rainfall shower mixers and continuous hot water line.',
      hotspots: [
        { id: 'h-bath-1', label: 'Rocell Rain Shower', description: 'Thermostatic anti-scald pressure valves for luxurious bathroom sessions.', x: 48, y: 45 },
        { id: 'h-bath-2', label: 'Instant Water Heater', description: 'Central solar hybrid system with electrical backup units.', x: 85, y: 25 }
      ],
      paths: [
        { targetRoomId: 'bedroom1', label: 'Return to Master Bedroom', x: 50, y: 88, angle: 'back' }
      ]
    },
    {
      id: 'balcony',
      name: 'Scenic Sunset Balcony',
      imageUrl: 'https://images.unsplash.com/photo-1502672260266-1c1ef2d93688?auto=format&fit=crop&w=1200&q=80',
      description: 'Spacious concrete balcony with continuous sunset visual access.',
      hotspots: [
        { id: 'h-bal-1', label: 'Structural Steel Railings', description: 'Galvanized marine-grade coat to prevent rusting under local monsoon salt mist.', x: 50, y: 80 }
      ],
      paths: [
        { targetRoomId: 'kitchen', label: 'Walk back to Kitchen', x: 50, y: 90, angle: 'back' }
      ]
    },
    {
      id: 'garden',
      name: 'Lush boundary Garden',
      imageUrl: 'https://images.unsplash.com/photo-1500382017468-9049fed747ef?auto=format&fit=crop&w=1200&q=80',
      description: 'Professionally landscaped backyard lawn equipped with automatic sprinkler systems.',
      hotspots: [
        { id: 'h-gar-1', label: 'Water Sump Tank', description: '4,000 Liter underground storage with automated water pressure pump.', x: 45, y: 85 }
      ],
      paths: [
        { targetRoomId: 'entrance', label: 'Return to Verandah Entrance', x: 20, y: 65, angle: 'left' }
      ]
    }
  ];

  // Selected state indices
  const [activeRoomId, setActiveRoomId] = useState<string>('entrance');
  const [selectedHotspotId, setSelectedHotspotId] = useState<string | null>(null);
  const [loading, setLoading] = useState<boolean>(true);
  const [rotationAngle, setRotationAngle] = useState<number>(0); // 0-360 deg proxy

  // Simulating the loading delay of a real point cloud or lightmap file
  useEffect(() => {
    setLoading(true);
    const timer = setTimeout(() => {
      setLoading(false);
    }, 1200);
    return () => clearTimeout(timer);
  }, [activeRoomId]);

  const activeRoom = rooms.find(r => r.id === activeRoomId) || rooms[0];

  const handleWalk = (targetId: string) => {
    setSelectedHotspotId(null);
    setActiveRoomId(targetId);
  };

  const handleRotate = (direction: 'left' | 'right') => {
    setRotationAngle(prev => {
      const delta = direction === 'left' ? -45 : 45;
      const computed = (prev + delta) % 360;
      return computed < 0 ? 360 + computed : computed;
    });
  };

  // Safe helper to find hotspot details
  const activeHotspotObj = activeRoom.hotspots.find(h => h.id === selectedHotspotId);

  return (
    <div className="walk-tour fixed inset-0 z-50 bg-black text-white flex flex-col font-sans select-none overflow-hidden">
      {/* 1. TOP STATUS BAR HUD OVERLAY */}
      <header className="bg-black/85 border-b border-gray-900 p-4 shrink-0 flex items-center justify-between z-10">
        <div className="flex items-center gap-3">
          <div className="bg-linear-to-r from-teal-500 to-indigo-500 rounded-full h-8 w-8 flex items-center justify-center text-white">
            <Compass className="h-4.5 w-4.5 animate-spin-slow text-yellow-300" />
          </div>
          <div>
            <div className="flex items-center gap-2">
              <span className="text-[10px] font-bold tracking-wider uppercase text-teal-400 bg-teal-900/60 px-2 py-0.5 rounded border border-teal-800">
                AI Walkable Tour v1.2
              </span>
              <span className="text-[10px] text-gray-400">• Path-based stroll nodes</span>
            </div>
            <h1 className="text-sm font-bold truncate max-w-sm sm:max-w-md">{property.title}</h1>
          </div>
        </div>

        <div className="flex items-center gap-3">
          {/* Price overlay */}
          <div className="hidden sm:block text-right">
            <p className="text-[9px] text-gray-500 uppercase tracking-widest font-bold">Property Price</p>
            <p className="text-sm font-bold font-mono text-teal-400">{formatLKR(property.priceLKR)}</p>
          </div>

          <button
            onClick={onExitTour}
            aria-label="Exit Walkthrough"
            className="bg-gray-900 hover:bg-gray-800 border border-gray-800 text-white p-2 rounded-xl transition-all cursor-pointer flex items-center gap-1.5 text-xs font-semibold"
          >
            <X className="h-4 w-4" />
            <span className="hidden sm:inline">Exit Walkthrough</span>
          </button>
        </div>
      </header>

      {/* 2. MAIN 3D WORKSPACE STAGE */}
      <div className="flex-1 min-h-0 relative bg-neutral-950 flex flex-col md:flex-row">
        {/* ROOM NAVIGATION SIDEBAR */}
        <aside className="hidden md:flex flex-col w-64 bg-zinc-950 border-r border-zinc-900 p-4 shrink-0 z-10 space-y-4">
          <div className="space-y-1">
            <h3 className="text-xs font-bold text-teal-400 uppercase tracking-wider flex items-center gap-1.5">
              <Layers className="h-4 w-4" /> Room Transitions
            </h3>
            <p className="text-[10px] text-gray-500">Jump directly to reconstruct models</p>
          </div>

          <div className="flex-1 space-y-1 overflow-y-auto">
            {rooms.map(room => (
              <button
                key={room.id}
                onClick={() => handleWalk(room.id)}
                className={`w-full text-left p-2.5 rounded-xl text-xs font-medium flex items-center justify-between transition-colors border group ${
                  activeRoomId === room.id
                    ? 'bg-teal-900/40 border-teal-500/50 text-white'
                    : 'bg-zinc-900 border-zinc-900/30 text-gray-400 hover:text-white hover:bg-zinc-805'
                }`}
              >
                <div className="flex items-center gap-2">
                  <span className={`h-2.5 w-2.5 rounded-full ${activeRoomId === room.id ? 'bg-teal-400 scale-110' : 'bg-gray-600'}`}></span>
                  <span>{room.name}</span>
                </div>
                <ChevronRight className="h-3 w-3 text-gray-600 group-hover:text-gray-300" />
              </button>
            ))}
          </div>

          <div className="bg-zinc-900/60 p-3.5 rounded-xl border border-zinc-900 text-center space-y-2">
            <p className="text-[10px] text-gray-400 leading-relaxed font-sans">
              Owner Verified Direct Item. No dual broker lists. Talk to Rohan directly.
            </p>
            <WhatsAppButton phone={property.ownerPhone} label="Click to message" />
          </div>
        </aside>

        {/* ACTIVE STAGE VIEWPORT */}
        <div className="flex-1 min-h-0 relative bg-black flex items-center justify-center overflow-hidden">
          {loading ? (
            <div className="space-y-3 text-center z-10">
              <div className="h-10 w-10 rounded-full border-2 border-teal-500 border-t-transparent animate-spin mx-auto"></div>
              <div className="space-y-1">
                <p className="text-sm font-semibold text-teal-400 animate-pulse uppercase tracking-wider">Baking depth map for {activeRoom.name}...</p>
                <p className="text-[10px] text-gray-500">WalkEstate Sri Lanka AI cloud compilation sandbox</p>
              </div>
            </div>
          ) : (
            <>
              {/* LARGE HIGH FIDELITY ROOM IMAGE */}
              <div className="absolute inset-0 select-none overflow-hidden flex items-center justify-center">
                <img
                  src={activeRoom.imageUrl}
                  alt={activeRoom.name}
                  referrerPolicy="no-referrer"
                  style={{
                    transform: `scale(1.08) rotate(${rotationAngle * 0.03}deg)`,
                    filter: 'brightness(0.92)'
                  }}
                  className="w-full h-full object-cover transition-all duration-700 ease-out pointer-events-none"
                />
                
                {/* Simulated ambient VR scan-line filter */}
                <div className="absolute inset-x-0 bottom-0 top-0 pointer-events-none bg-linear-to-b from-neutral-950/20 via-transparent to-neutral-950/60"></div>
              </div>

              {/* FLOATING HOVER PIN COORD LABELS */}
              {activeRoom.hotspots.map(spot => (
                <button
                  key={spot.id}
                  onClick={() => setSelectedHotspotId(selectedHotspotId === spot.id ? null : spot.id)}
                  style={{ left: `${spot.x}%`, top: `${spot.y}%` }}
                  className="absolute -translate-x-1/2 -translate-y-1/2 z-10 transition-transform hover:scale-110 flex flex-col items-center cursor-pointer"
                >
                  <div className={`h-5 w-5 rounded-full flex items-center justify-center transition-colors shadow-md relative ${
                    selectedHotspotId === spot.id ? 'bg-indigo-600 text-white' : 'bg-teal-500 text-white border-2 border-white animate-bounce'
                  }`}>
                    <Info className="h-3 w-3" />
                  </div>
                  {/* Small tag label close to pin */}
                  <span className="mt-1 bg-black/75 backdrop-blur-xs px-2 py-0.5 rounded text-[9px] font-bold tracking-wide border border-zinc-800 text-teal-300">
                    {spot.label}
                  </span>
                </button>
              ))}

              {/* OVERLAY WALKER INTERACTIVE HUD DOTS */}
              {activeRoom.paths.map((path, idx) => {
                return (
                  <button
                    key={idx}
                    onClick={() => handleWalk(path.targetRoomId)}
                    style={{ left: `${path.x}%`, top: `${path.y}%` }}
                    className="absolute -translate-x-1/2 -translate-y-1/2 z-20 group flex flex-col items-center cursor-pointer uppercase transition-all scale-95 hover:scale-105"
                  >
                    <div className="bg-white/80 group-hover:bg-teal-505 backdrop-blur-md text-teal-900 border border-teal-500 p-2.5 rounded-full shadow-lg flex items-center justify-center transition-all animate-pulse">
                      <ArrowUp className={`h-4.5 w-4.5 ${
                        path.angle === 'left' ? '-rotate-90 text-teal-800' :
                        path.angle === 'right' ? 'rotate-90 text-teal-850' :
                        path.angle === 'back' ? 'rotate-180 text-teal-850' : 'text-teal-850'
                      }`} />
                    </div>
                    <span className="mt-1 bg-teal-900 text-white font-bold text-[8px] md:text-[9px] px-2 py-0.5 rounded-full border border-teal-500 tracking-wide shadow-md">
                      {path.label}
                    </span>
                  </button>
                );
              })}

              {/* HUD ROTATION COMPASS BUTTONS */}
              <div className="absolute bottom-6 left-6 z-20 flex bg-black/75 p-1.5 rounded-xl border border-zinc-800 gap-1 backdrop-blur-xs">
                <button
                  onClick={() => handleRotate('left')}
                  title="Rotate Camera Left"
                  aria-label="Rotate camera left"
                  className="p-1.5 bg-zinc-900 hover:bg-zinc-800 text-gray-300 hover:text-white rounded-md cursor-pointer transition-colors"
                >
                  <ArrowLeft className="h-4 w-4" />
                </button>
                <div className="px-2.5 flex items-center text-[10px] font-mono text-teal-400 select-none font-bold">
                  {rotationAngle}° Comp
                </div>
                <button
                  onClick={() => handleRotate('right')}
                  title="Rotate Camera Right"
                  aria-label="Rotate camera right"
                  className="p-1.5 bg-zinc-900 hover:bg-zinc-800 text-gray-300 hover:text-white rounded-md cursor-pointer transition-colors"
                >
                  <ArrowRight className="h-4 w-4" />
                </button>
              </div>

              {/* MINI FLOOR BLUEPRINT RADAR BOX */}
              <div className="absolute bottom-6 right-6 z-20 bg-black/75 border border-zinc-800 rounded-2xl p-3 inline-flex flex-col items-center backdrop-blur-xs w-36 text-center select-none">
                <span className="text-[8px] font-bold text-gray-400 uppercase tracking-widest mb-1.5 flex items-center gap-1">
                  <Map className="h-3 w-3 text-teal-500" /> Active Radar
                </span>
                
                {/* Grid Schematic Canvas Simulation */}
                <div className="h-20 w-28 bg-zinc-900/80 rounded-lg relative overflow-hidden border border-zinc-800/40">
                  {/* Blinking Nodes following active position */}
                  <div className={`absolute h-2 w-2 rounded-full bg-teal-400 ring-4 ring-teal-900/35 left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2 animate-ping`}></div>
                  
                  {/* Radar angle cone indicator */}
                  <div 
                    style={{ transform: `rotate(${rotationAngle}deg)` }}
                    className="absolute w-12 h-12 bg-teal-500/10 border-r border-t border-teal-500/30 -left-6 -top-6 rounded-tr-full origin-bottom-right transition-transform duration-300"
                  ></div>

                  {/* Dummy rooms layout wireframe */}
                  <div className="absolute inset-2 border border-dashed border-gray-800 rounded-sm pointer-events-none flex items-center justify-center">
                    <span className="text-[7px] text-gray-650 opacity-40 uppercase font-mono">B-GRID PLAN v12</span>
                  </div>
                </div>
                <span className="text-[10px] font-bold mt-1.5 text-white truncate max-w-full">{activeRoom.name}</span>
              </div>
            </>
          )}
        </div>
      </div>

      {/* 3. FOOTER INFO DETAILS HUD BAR */}
      <footer className="bg-zinc-950 px-4 py-3 shrink-0 border-t border-zinc-910 flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-3 z-10">
        {selectedHotspotId && activeHotspotObj ? (
          <div className="flex-1 bg-indigo-950/70 text-indigo-100 border border-indigo-900/50 p-2.5 rounded-xl flex gap-3 animate-slide-up">
            <Info className="h-5 w-5 text-indigo-400 shrink-0" />
            <div className="space-y-0.5">
              <span className="text-[10px] font-bold text-indigo-300 uppercase tracking-wider">Tech Spec: {activeHotspotObj.label}</span>
              <p className="text-xs leading-relaxed font-sans">{activeHotspotObj.description}</p>
            </div>
          </div>
        ) : (
          <div className="flex-1 text-gray-400 text-xs flex items-center gap-2">
            <Sparkles className="h-4 w-4 text-yellow-500 shrink-0" />
            <p className="leading-relaxed">
              <strong>WalkEstate Street View walkthrough is path-constrained.</strong> Click the directional arrows floating inside the room to smoothly stroll to and inspect alternative segments of the home.
            </p>
          </div>
        )}

        {/* Collapsed controls selection bar for mobile users */}
        <div className="flex justify-end gap-2 shrink-0 sm:ml-4">
          <WhatsAppButton 
            phone={property.ownerPhone} 
            label="Enquire Directly"
            messageText={`Hello. I am calling regarding your property ${property.title}. I am viewing the 3D Walkthrough room "${activeRoom.name}" and would love to chat.`}
          />
        </div>
      </footer>
    </div>
  );
};
