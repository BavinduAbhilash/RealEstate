import React, { useState, useMemo } from 'react';
import { Search, Filter, MapPin, SlidersHorizontal, Eye, Heart, HelpCircle, Check, RotateCcw } from 'lucide-react';
import { PropertyListing, PropertyType, AppLanguage } from '../types';
import { translations } from '../data/translations';
import { PriceTag, AIWalkableTourBadge, formatLKR } from './SharedComponents';

interface SearchPageProps {
  currentLang: AppLanguage;
  listings: PropertyListing[];
  onNavigateToDetails: (id: string) => void;
  onNavigateToTour: (tourId: string) => void;
}

export const SearchPage: React.FC<SearchPageProps> = ({
  currentLang,
  listings,
  onNavigateToDetails,
  onNavigateToTour
}) => {
  const t = translations[currentLang] || translations.en;
  
  // Real active filter states
  const [searchQuery, setSearchQuery] = useState('');
  const [selectedType, setSelectedType] = useState<PropertyType | 'All'>('All');
  const [selectedDistrict, setSelectedDistrict] = useState<string>('All');
  const [selectedCity, setSelectedCity] = useState<string>('All');
  const [maxPrice, setMaxPrice] = useState<number>(150000000); // 150M LKR max
  const [minBedrooms, setMinBedrooms] = useState<number | 'Any'>('Any');
  const [onlyAITour, setOnlyAITour] = useState<boolean>(false);
  const [onlyVerified, setOnlyVerified] = useState<boolean>(false);
  
  // Saved properties tracker loaded live in memory
  const [savedPropertyIds, setSavedPropertyIds] = useState<string[]>([]);

  // Unique list of districts for the filter dropdown
  const districts = useMemo(() => {
    const districtsSet = new Set<string>();
    listings.forEach(l => {
      if (l.location.district) districtsSet.add(l.location.district);
    });
    return Array.from(districtsSet);
  }, [listings]);

  // Unique list of cities based on selected district or all list
  const cities = useMemo(() => {
    const citiesSet = new Set<string>();
    listings.forEach(l => {
      if (selectedDistrict === 'All' || l.location.district === selectedDistrict) {
        if (l.location.city) citiesSet.add(l.location.city);
      }
    });
    return Array.from(citiesSet);
  }, [listings, selectedDistrict]);

  // Reset filters helper
  const handleResetFilters = () => {
    setSearchQuery('');
    setSelectedType('All');
    setSelectedDistrict('All');
    setSelectedCity('All');
    setMaxPrice(150000000);
    setMinBedrooms('Any');
    setOnlyAITour(false);
    setOnlyVerified(false);
  };

  // Toggle saved property ID
  const handleToggleSave = (id: string, e: React.MouseEvent) => {
    e.stopPropagation();
    setSavedPropertyIds(prev => 
      prev.includes(id) ? prev.filter(pId => pId !== id) : [...prev, id]
    );
  };

  // Live memoized filtering logic
  const filteredListings = useMemo(() => {
    return listings.filter(item => {
      // 1. Title/Description Query
      const matchesQuery = searchQuery === '' || 
        item.title.toLowerCase().includes(searchQuery.toLowerCase()) ||
        item.description.toLowerCase().includes(searchQuery.toLowerCase()) ||
        item.location.city.toLowerCase().includes(searchQuery.toLowerCase());

      // 2. Property Type
      const matchesType = selectedType === 'All' || item.type === selectedType;

      // 3. District
      const matchesDistrict = selectedDistrict === 'All' || item.location.district === selectedDistrict;

      // 4. City
      const matchesCity = selectedCity === 'All' || item.location.city === selectedCity;

      // 5. Max Price
      const matchesPrice = item.priceLKR <= maxPrice;

      // 6. Bedrooms filter
      const matchesBedrooms = minBedrooms === 'Any' || 
        (item.bedrooms !== undefined && item.bedrooms >= Number(minBedrooms));

      // 7. AI Tour available toggle
      const matchesTour = !onlyAITour || item.walkTourEnabled;

      // 8. Verified Owner toggle
      const matchesVerified = !onlyVerified || item.verifiedOwner;

      return matchesQuery && matchesType && matchesDistrict && matchesCity && matchesPrice && matchesBedrooms && matchesTour && matchesVerified;
    });
  }, [listings, searchQuery, selectedType, selectedDistrict, selectedCity, maxPrice, minBedrooms, onlyAITour, onlyVerified]);

  return (
    <div className="walk-search space-y-6">
      {/* Search Header Banner */}
      <div className="bg-linear-to-r from-teal-900 to-indigo-950 text-white rounded-3xl p-6 sm:p-8 border border-teal-850">
        <h2 className="text-xl sm:text-2xl font-display font-medium mb-2">{t.searchProperties}</h2>
        <p className="text-xs text-teal-200/85 max-w-lg mb-6 leading-relaxed">
          Stroll virtually inside houses located in Western, Southern, and Central provinces of Sri Lanka. Connect directly with owners. No listing duplication.
        </p>

        {/* Big Search Input bar inside banner */}
        <div className="relative bg-white text-gray-900 rounded-2xl flex items-center p-1 border border-teal-800 shadow-md">
          <Search className="h-5 w-5 text-gray-400 ml-3 shrink-0" />
          <input
            type="text"
            className="w-full text-xs sm:text-sm pl-2 pr-4 py-2.5 focus:outline-hidden"
            placeholder="Search by keywords, city, e.g. Malabe, 4-bedroom, apartment..."
            value={searchQuery}
            onChange={e => setSearchQuery(e.target.value)}
          />
          <button
            onClick={() => handleResetFilters()}
            className="hidden sm:flex items-center gap-1 bg-gray-50 text-gray-600 hover:bg-gray-100 text-xs px-3 py-2 rounded-xl transition-colors font-semibold shrink-0 cursor-pointer"
          >
            <RotateCcw className="h-3.5 w-3.5" />
            Clear
          </button>
        </div>
      </div>

      <div className="flex flex-col lg:flex-row gap-4">
        {/* FILTERS PANEL CODES */}
        <aside className="lg:w-64 bg-white border border-slate-200 rounded-lg p-4 shadow-xs shrink-0 self-start space-y-4">
          <div className="flex items-center justify-between border-b border-slate-250 pb-2">
            <span className="text-[11px] font-bold text-slate-800 flex items-center gap-1.5 uppercase tracking-wider">
              <SlidersHorizontal className="h-3.5 w-3.5 text-teal-650" /> Filter Criteria
            </span>
            <button 
              onClick={handleResetFilters}
              className="text-[10px] text-teal-605 hover:text-teal-800 font-bold"
            >
              Reset
            </button>
          </div>

          {/* Type Selector */}
          <div className="space-y-1.5">
            <label className="text-[10px] font-bold text-slate-500 uppercase tracking-wide">Property Type</label>
            <div className="grid grid-cols-2 gap-1">
              {['All', 'House', 'Apartment', 'Land', 'Commercial'].map((type) => (
                <button
                  key={type}
                  onClick={() => setSelectedType(type as PropertyType | 'All')}
                  className={`px-2 py-1 text-[11px] rounded text-left transition-colors font-semibold ${
                    selectedType === type
                      ? 'bg-teal-600 text-white font-bold'
                      : 'bg-slate-100 text-slate-700 hover:bg-slate-200'
                  }`}
                >
                  {type}
                </button>
              ))}
            </div>
          </div>

          {/* District Dropdown */}
          <div className="space-y-1">
            <label className="text-[10px] font-bold text-slate-500 uppercase tracking-wide">District</label>
            <select
              value={selectedDistrict}
              onChange={e => {
                setSelectedDistrict(e.target.value);
                setSelectedCity('All'); // Reset city on district change
              }}
              className="w-full text-xs px-2 py-1.5 bg-slate-50 border border-slate-200 rounded focus:outline-teal-500 font-medium"
            >
              <option value="All">All Districts</option>
              {districts.map(d => (
                <option key={d} value={d}>{d}</option>
              ))}
            </select>
          </div>

          {/* City Dropdown */}
          <div className="space-y-1">
            <label className="text-[10px] font-bold text-slate-500 uppercase tracking-wide">City / Suburb</label>
            <select
              value={selectedCity}
              onChange={e => setSelectedCity(e.target.value)}
              className="w-full text-xs px-2 py-1.5 bg-slate-50 border border-slate-200 rounded focus:outline-teal-500 font-medium font-sans"
              disabled={selectedDistrict === 'All'}
            >
              <option value="All">All Cities</option>
              {cities.map(c => (
                <option key={c} value={c}>{c}</option>
              ))}
            </select>
            {selectedDistrict === 'All' && (
              <p className="text-[9px] text-slate-400">Select a district to filter cities.</p>
            )}
          </div>

          {/* Price Range (LKR Slider) */}
          <div className="space-y-2">
            <div className="flex justify-between items-center text-[11px] font-bold text-gray-650 uppercase">
              <span>Max Budget LKR</span>
              <span className="text-teal-650 font-mono font-bold text-[10px] bg-teal-50 px-1.5 py-0.5 rounded">
                ≤ {maxPrice >= 100000000 ? `${(maxPrice / 10000000).toFixed(1)} Cr` : `${(maxPrice / 100000).toFixed(1)} Lk`}
              </span>
            </div>
            <input
              type="range"
              min={1000000}
              max={150000000}
              step={1000000}
              value={maxPrice}
              onChange={e => setMaxPrice(Number(e.target.value))}
              className="w-full accent-teal-600 cursor-ew-resize h-1 bg-gray-100 rounded-lg appearance-none"
            />
            <div className="flex justify-between text-[9px] text-gray-400 font-mono font-medium">
              <span>Rs. 10 Lakhs</span>
              <span>Rs. 15 Crores</span>
            </div>
          </div>

          {/* Minimum Bedrooms */}
          <div className="space-y-2">
            <label className="text-[11px] font-bold text-gray-650 uppercase">Min Bed Rooms</label>
            <div className="flex gap-1 bg-gray-100 p-0.5 rounded-lg">
              {['Any', '1', '2', '3', '4'].map(bed => (
                <button
                  key={bed}
                  onClick={() => setMinBedrooms(bed === 'Any' ? 'Any' : Number(bed))}
                  className={`flex-1 text-center py-1 rounded text-xs transition-colors font-medium ${
                    (bed === 'Any' && minBedrooms === 'Any') || (bed !== 'Any' && minBedrooms === Number(bed))
                      ? 'bg-white text-teal-850 font-semibold shadow-xs'
                      : 'text-gray-500 hover:text-gray-900'
                  }`}
                >
                  {bed}
                </button>
              ))}
            </div>
          </div>

          {/* Interactive Badges & Verification Toggles */}
          <div className="space-y-3.5 pt-2 border-t border-gray-100">
            <label className="text-[11px] font-bold text-gray-650 uppercase block">WalkEstate Quality Badges</label>

            <button
              onClick={() => setOnlyAITour(prev => !prev)}
              className={`w-full flex items-center justify-between text-xs p-2.5 rounded-xl border text-left transition-colors font-medium ${
                onlyAITour ? 'bg-teal-50 border-teal-200 text-teal-800' : 'bg-gray-50 border-gray-100 text-gray-500 hover:bg-gray-100'
              }`}
            >
              <span className="flex items-center gap-1.5">
                <span className="h-2 w-2 rounded-full bg-indigo-500"></span>
                <span>{t.walkTourOnly}</span>
              </span>
              <span className={`h-4.5 w-4.5 rounded-md border flex items-center justify-center ${onlyAITour ? 'bg-teal-600 text-white border-teal-600' : 'bg-white border-gray-300'}`}>
                {onlyAITour && <Check className="h-3.5 w-3.5" />}
              </span>
            </button>

            <button
              onClick={() => setOnlyVerified(prev => !prev)}
              className={`w-full flex items-center justify-between text-xs p-2.5 rounded-xl border text-left transition-colors font-medium ${
                onlyVerified ? 'bg-teal-50 border-teal-200 text-teal-800' : 'bg-gray-50 border-gray-100 text-gray-500 hover:bg-gray-100'
              }`}
            >
              <span className="flex items-center gap-1.5">
                <span className="h-2 w-2 rounded-full bg-teal-500"></span>
                <span>{t.verifiedOnly}</span>
              </span>
              <span className={`h-4.5 w-4.5 rounded-md border flex items-center justify-center ${onlyVerified ? 'bg-teal-600 text-white border-teal-600' : 'bg-white border-gray-300'}`}>
                {onlyVerified && <Check className="h-3.5 w-3.5" />}
              </span>
            </button>
          </div>
        </aside>

        {/* PROPERTY LIST CARDS */}
        <main className="flex-1 space-y-4">
          <div className="flex items-center justify-between text-xs text-gray-500 pb-2 border-b border-gray-50">
            <span className="font-medium">Found <span className="text-gray-900 font-bold">{filteredListings.length}</span> Direct Properties</span>
            <span>All Listings Checked • Updated Live</span>
          </div>

          {filteredListings.length === 0 ? (
            <div className="bg-white border border-gray-100 rounded-3xl p-12 text-center max-w-lg mx-auto space-y-4">
              <div className="bg-teal-50 h-12 w-12 rounded-full flex items-center justify-center mx-auto text-teal-600">
                <Search className="h-6 w-6" />
              </div>
              <div className="space-y-1">
                <h4 className="font-semibold text-gray-900 text-sm">No Properties Fit This Search</h4>
                <p className="text-xs text-gray-500 leading-relaxed">
                  We currently have no direct-owner listings matching those extreme filters. Try modifying your maximum price range or viewing outside your selected suburb area.
                </p>
              </div>
              <button
                onClick={handleResetFilters}
                className="bg-teal-600 hover:bg-teal-700 text-white text-xs px-4 py-2 rounded-xl transition-colors font-medium active:scale-98"
              >
                Reset Search Filters
              </button>
            </div>
          ) : (
            <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
              {filteredListings.map(property => {
                const isSaved = savedPropertyIds.includes(property.id);

                return (
                  <div
                    key={property.id}
                    className="bg-white border border-slate-200 hover:border-teal-500/50 hover:shadow-xs rounded-lg p-3.5 transition-all flex flex-col justify-between group cursor-pointer"
                    onClick={() => onNavigateToDetails(property.id)}
                  >
                    <div className="space-y-3">
                      {/* Property Card Thumbnail */}
                      <div className="relative rounded-md overflow-hidden h-40 bg-slate-50">
                        <img
                          src={property.images[0]}
                          alt={property.title}
                          referrerPolicy="no-referrer"
                          className="w-full h-full object-cover group-hover:scale-105 transition-transform duration-500"
                        />
                        <div className="absolute top-2 left-2 flex flex-col gap-1 items-start z-10">
                          {property.walkTourEnabled && <AIWalkableTourBadge status={property.walkTourStatus} localVideoModel={Boolean(property.walkTourManifestUrl)} />}
                          {property.verifiedOwner && (
                            <span className="bg-slate-900 border border-slate-800 text-white text-[9px] px-2 py-0.5 rounded font-bold uppercase tracking-wider">
                              Verified Direct
                            </span>
                          )}
                        </div>

                        {/* Save Button */}
                        <button
                          onClick={(e) => handleToggleSave(property.id, e)}
                          aria-label={isSaved ? `Remove ${property.title} from saved properties` : `Save ${property.title}`}
                          className={`absolute top-2 right-2 h-7 w-7 rounded flex items-center justify-center transition-colors backdrop-blur-md ${
                            isSaved ? 'bg-rose-50 text-rose-600' : 'bg-slate-905/65 text-white hover:bg-slate-900/85'
                          }`}
                        >
                          <Heart className={`h-4 w-4 ${isSaved ? 'fill-rose-600' : ''}`} />
                        </button>
                      </div>

                      <div className="space-y-1">
                        <div className="flex items-center gap-1.5 text-gray-500 text-[10px] font-medium font-mono uppercase">
                          <span>{property.type}</span>
                          <span>•</span>
                          <span>For {property.saleOrRent}</span>
                        </div>
                        <h4 className="font-display font-semibold text-gray-950 text-sm sm:text-base group-hover:text-teal-700 transition-colors truncate">
                          {property.title}
                        </h4>
                        <p className="text-xs text-gray-500 flex items-center gap-1">
                          <MapPin className="h-3.5 w-3.5 text-rose-500" />
                          <span>{property.location.area}, {property.location.city} ({property.location.district})</span>
                        </p>
                      </div>

                      {/* Property attributes Row */}
                      <div className="grid grid-cols-3 gap-1.5 py-2 border-y border-gray-50 text-[10px] text-gray-500 font-sans">
                        {property.bedrooms !== undefined && (
                          <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md text-gray-800">
                            <strong>{property.bedrooms}</strong> Bedrooms
                          </div>
                        )}
                        {property.bathrooms !== undefined && (
                          <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md text-gray-800">
                            <strong>{property.bathrooms}</strong> Bathrooms
                          </div>
                        )}
                        {property.landSizePerches ? (
                          <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md text-gray-800">
                            <strong>{property.landSizePerches}</strong> Perches
                          </div>
                        ) : property.floorAreaSqFt ? (
                          <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md text-gray-800 text-ellipsis overflow-hidden whitespace-nowrap">
                            <strong>{property.floorAreaSqFt}</strong> SqFt
                          </div>
                        ) : (
                          <div className="text-center font-medium bg-gray-50 p-1.5 rounded-md text-gray-800">
                            Immediate Use
                          </div>
                        )}
                      </div>
                    </div>

                    <div className="space-y-3 pt-3">
                      <div className="flex items-center justify-between">
                        <PriceTag amount={property.priceLKR} saleOrRent={property.saleOrRent} />
                        {property.lawyerReviewed && (
                          <span className="text-[9px] text-teal-850 bg-teal-50 font-bold border border-teal-100 px-2 py-0.5 rounded-full">
                            Lawyer Approved
                          </span>
                        )}
                      </div>

                      <div className="grid grid-cols-3 gap-2">
                        <button
                          onClick={() => onNavigateToDetails(property.id)}
                          className="col-span-2 text-center text-xs py-2 bg-gray-900 border border-gray-900 text-white font-medium rounded-xl transition-colors hover:bg-gray-800 cursor-pointer text-ellipsis overflow-hidden"
                        >
                          {t.viewPropertyButton}
                        </button>

                        <button
                          onClick={(e) => {
                            e.stopPropagation();
                            if (property.walkTourEnabled && property.walkTourUrl) {
                              onNavigateToTour(property.walkTourUrl);
                            } else {
                              onNavigateToDetails(property.id);
                            }
                          }}
                          disabled={!property.walkTourEnabled}
                          className={`text-xs py-1.5 rounded-xl font-bold flex items-center justify-center gap-1 transition-colors ${
                            property.walkTourEnabled 
                              ? 'bg-teal-50 border border-teal-200 text-teal-800 hover:bg-teal-100' 
                              : 'bg-gray-50 border border-gray-100 text-gray-300 cursor-not-allowed'
                          }`}
                        >
                          <Eye className="h-3.5 w-3.5" /> 3D
                        </button>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          )}
        </main>
      </div>
    </div>
  );
};
