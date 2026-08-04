import React, { useState, useMemo } from 'react';
import { 
  ArrowLeft, MapPin, ShieldCheck, ShieldAlert, Heart, Calendar, 
  MessageSquare, Users, Sparkles, Video, HelpCircle, Check, Play, UserCircle
} from 'lucide-react';
import { PropertyListing, AppLanguage, Lead } from '../types';
import { translations } from '../data/translations';
import { PriceTag, AIWalkableTourBadge, WhatsAppButton, formatLKR } from './SharedComponents';

interface DetailsPageProps {
  currentLang: AppLanguage;
  property: PropertyListing;
  allProperties: PropertyListing[];
  onNavigateBack: () => void;
  onNavigateToTour: (tourId: string) => void;
  onNavigateToDetails: (id: string) => void;
  onSubmitContactForm: (leadData: Partial<Lead>) => void;
}

export const DetailsPage: React.FC<DetailsPageProps> = ({
  currentLang,
  property,
  allProperties,
  onNavigateBack,
  onNavigateToTour,
  onNavigateToDetails,
  onSubmitContactForm
}) => {
  const t = translations[currentLang] || translations.en;

  const [activeImageIdx, setActiveImageIdx] = useState(0);
  const [leadName, setLeadName] = useState('');
  const [leadPhone, setLeadPhone] = useState('');
  const [leadEmail, setLeadEmail] = useState('');
  const [leadMessage, setLeadMessage] = useState(`Hello ${property.ownerName}, I am interested in your property "${property.title}". I watched the virtual walkthrough and would like to request the verified property details and discuss a site visit.`);
  const [visitDate, setVisitDate] = useState('');
  const [visitTime, setVisitTime] = useState('');
  const [visitSuccess, setVisitSuccess] = useState(false);
  const [formSubmitted, setFormSubmitted] = useState(false);
  const hasCoreSpecs = [property.bedrooms, property.bathrooms, property.landSizePerches, property.floorAreaSqFt]
    .some(value => value !== undefined && value !== 0);
  const hasDirectPhone = property.ownerPhone.trim().length > 0;

  // Filter similar properties (exclude current, matching same district or type)
  const similarProperties = useMemo(() => {
    return allProperties
      .filter(p => p.id !== property.id && (p.location.district === property.location.district || p.type === property.type))
      .slice(0, 3);
  }, [allProperties, property]);

  const handleContactSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!leadName || !leadPhone) return;

    onSubmitContactForm({
      buyerName: leadName,
      buyerPhone: leadPhone,
      buyerEmail: leadEmail,
      message: leadMessage,
      propertyId: property.id,
      propertyTitle: property.title
    });

    setFormSubmitted(true);
    setTimeout(() => {
      setFormSubmitted(false);
      // Clean inputs
      setLeadName('');
      setLeadPhone('');
      setLeadEmail('');
    }, 4500);
  };

  const handleVisitSchedule = (e: React.FormEvent) => {
    e.preventDefault();
    if (!visitDate || !visitTime || !leadName || !leadPhone) return;

    onSubmitContactForm({
      buyerName: leadName,
      buyerPhone: leadPhone,
      buyerEmail: leadEmail,
      message: `SCHEDULED VISIT: Date: ${visitDate} at Time: ${visitTime}. Client ready for on-site visit. Notes: ${leadMessage}`,
      propertyId: property.id,
      propertyTitle: property.title
    });

    setVisitSuccess(true);
    setTimeout(() => {
      setVisitSuccess(false);
      setVisitDate('');
      setVisitTime('');
    }, 4500);
  };

  return (
    <div className="walk-details space-y-8 pb-16">
      {/* Back button Row */}
      <button
        onClick={onNavigateBack}
        className="inline-flex items-center gap-2 text-xs font-semibold text-gray-600 hover:text-teal-700 bg-white border border-gray-150 px-4 py-2 rounded-xl transition-all cursor-pointer shadow-2xs"
      >
        <ArrowLeft className="h-4 w-4" />
        <span>{t.backToSearch}</span>
      </button>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Main Side - Image Gallery, Descriptions, Specs */}
        <div className="lg:col-span-2 space-y-6">
          {/* Title and Price Info */}
          <div className="bg-white border border-gray-150 rounded-2xl p-5 shadow-2xs space-y-3.5">
            <div className="flex flex-wrap gap-2 justify-between items-start">
              <div className="space-y-1">
                <span className="text-[10px] font-bold text-teal-650 bg-teal-50 border border-teal-100 px-2 py-0.5 rounded-full uppercase tracking-wider">
                  {property.type} for {property.saleOrRent}
                </span>
                <h1 className="text-xl sm:text-2xl font-display font-bold text-gray-950">
                  {property.title}
                </h1>
                <p className="text-xs text-gray-500 flex items-center gap-1">
                  <MapPin className="h-4 w-4 text-rose-500" />
                  <span className="font-semibold">
                    {property.location.isPublicAddress
                      ? `${property.location.area}, ${property.location.city}, ${property.location.district} Province`
                      : `${property.location.area}, ${property.location.city}`}
                  </span>
                </p>
              </div>

              <div className="text-left sm:text-right space-y-1">
                <PriceTag amount={property.priceLKR} saleOrRent={property.saleOrRent} />
                <p className="text-[10px] text-gray-400">
                  {property.priceLKR > 0 ? 'Owner-listed price • No broker markup' : 'Price pending owner confirmation'}
                </p>
              </div>
            </div>

            {/* Core Specs Row */}
            {hasCoreSpecs && <div className="grid grid-cols-2 sm:grid-cols-4 gap-3 bg-gray-50 p-3.5 rounded-xl text-center">
              {property.bedrooms !== undefined && (
                <div className="space-y-0.5">
                  <span className="text-[10px] font-bold text-gray-400 uppercase">Bedrooms</span>
                  <p className="text-sm font-semibold text-gray-900">{property.bedrooms} Beds</p>
                </div>
              )}
              {property.bathrooms !== undefined && (
                <div className="space-y-0.5 border-l border-gray-200">
                  <span className="text-[10px] font-bold text-gray-400 uppercase">Bathrooms</span>
                  <p className="text-sm font-semibold text-gray-900">{property.bathrooms} Bath</p>
                </div>
              )}
              {property.landSizePerches ? (
                <div className="space-y-0.5 border-l border-gray-200">
                  <span className="text-[10px] font-bold text-gray-400 uppercase">Land Size</span>
                  <p className="text-sm font-semibold text-gray-900">{property.landSizePerches} Perches</p>
                </div>
              ) : null}
              {property.floorAreaSqFt ? (
                <div className="space-y-0.5 border-l border-gray-200">
                  <span className="text-[10px] font-bold text-gray-400 uppercase">Floor Area</span>
                  <p className="text-sm font-semibold text-gray-900">{property.floorAreaSqFt} SqFt</p>
                </div>
              ) : null}
            </div>}
          </div>

          {/* GALLERY CONTAINER */}
          <div className="space-y-3">
            <div className="relative rounded-2xl overflow-hidden h-72 sm:h-96 md:h-[420px] bg-gray-100 border border-gray-150">
              {property.walkTourManifestUrl && (
                <img
                  src={property.images[activeImageIdx]}
                  alt=""
                  aria-hidden="true"
                  className="absolute inset-0 h-full w-full scale-110 object-cover opacity-35 blur-2xl"
                />
              )}
              <img
                src={property.images[activeImageIdx]}
                alt={property.title}
                referrerPolicy="no-referrer"
                className={`relative h-full w-full transition-opacity duration-300 ${property.walkTourManifestUrl ? 'object-contain' : 'object-cover'}`}
              />
              <div className="absolute top-4 left-4 flex flex-col gap-2">
                {property.walkTourEnabled && <AIWalkableTourBadge status={property.walkTourStatus} localVideoModel={Boolean(property.walkTourManifestUrl)} />}
                <span className="bg-black/45 text-white text-[10px] px-2.5 py-1 rounded font-bold backdrop-blur-md">
                  Direct Owner Item
                </span>
              </div>
            </div>

            {/* Thumbnail Scroll */}
            <div className="flex gap-2 overflow-x-auto pb-1">
              {property.images.map((img, idx) => (
                <button
                  key={idx}
                  onClick={() => setActiveImageIdx(idx)}
                  aria-label={`View photo ${idx + 1} of ${property.title}`}
                  className={`relative h-16 w-24 rounded-lg overflow-hidden border-2 shrink-0 ${
                    activeImageIdx === idx ? 'border-teal-600' : 'border-transparent opacity-75'
                  }`}
                >
                  <img src={img} alt="Thumbnail" referrerPolicy="no-referrer" className="w-[100%] h-full object-cover" />
                </button>
              ))}
            </div>
          </div>

          {/* WALK TOUR CTA EMBED */}
          {property.walkTourEnabled && (
            <div className="bg-linear-to-tr from-teal-900 to-indigo-950 text-white p-6 rounded-2xl border border-teal-800 flex flex-col sm:flex-row justify-between items-center gap-6 shadow-md">
              <div className="space-y-2 text-center sm:text-left">
                <div className={`inline-flex items-center gap-1 text-[10px] font-bold px-2.5 py-0.5 rounded-full uppercase tracking-wider ${property.walkTourStatus === 'quality_failed' ? 'bg-amber-400 text-slate-950' : 'bg-teal-800 text-teal-200'}`}>
                  <Sparkles className="h-3 w-3" /> {property.walkTourStatus === 'quality_failed' ? 'Technical comparison · failed review' : property.walkTourManifestUrl ? 'Video-locked route · 18 stations' : 'Walkable 3D Tour Powered'}
                </div>
                <h3 className="text-md sm:text-lg font-display font-semibold">
                  {property.walkTourStatus === 'quality_failed' ? 'Inspect the failed reconstruction' : property.walkTourManifestUrl ? 'Walk through the AI-completed 360° home' : 'Take an indoor Street View Tour right now'}
                </h3>
                <p className="text-xs text-teal-200/80 leading-relaxed max-w-md">
                  {property.walkTourStatus === 'quality_failed'
                    ? property.walkTourQualityNote || 'This scan is incomplete and is available only for technical comparison.'
                    : property.walkTourManifestUrl
                      ? 'Drag to look in every direction, then walk through 18 source-locked stations using floor markers, forward/back controls, or the topology map.'
                      : 'Walk virtually room-by-room and inspect the property before arranging an in-person visit.'}
                </p>
              </div>

              <button
                onClick={() => property.walkTourUrl && onNavigateToTour(property.walkTourUrl)}
                className="bg-teal-500 hover:bg-teal-400 text-white font-bold text-xs sm:text-sm px-5 py-3 rounded-xl flex items-center justify-center gap-2 transition-transform shrink-0 shadow-md active:scale-[0.97] cursor-pointer"
              >
                <Play className="h-4 p-0.5 w-4 bg-white text-teal-800 rounded-full fill-teal-800" />
                {property.walkTourStatus === 'quality_failed' ? 'Open comparison scan' : property.walkTourManifestUrl ? 'Open 360° Street View' : 'Launch 3D Stroll Viewer'}
              </button>
            </div>
          )}

          {/* Descriptions & Private Address warning */}
          <div className="bg-white border border-gray-150 rounded-2xl p-5 space-y-4 shadow-2xs">
            <h3 className="text-base font-semibold text-gray-900 border-b border-gray-50 pb-2">Listing Description</h3>
            <p className="text-xs sm:text-sm text-gray-750 leading-relaxed whitespace-pre-line font-sans">
              {property.description}
            </p>

            <div className="bg-amber-50 border border-amber-200 p-4 rounded-xl flex gap-3">
              <ShieldAlert className="h-5 w-5 text-amber-700 shrink-0 mt-0.5" />
              <div className="space-y-1">
                <span className="text-xs font-bold text-amber-800 uppercase tracking-wide">Privacy & Exact Coordinates Note</span>
                <p className="text-[11px] text-amber-700 leading-relaxed font-sans">
                  {t.warningExactLocation} Only approximately mapped coordinates (near {property.location.city}) are publicly shared to avoid unnecessary unannounced visitors or third-party broker harassment.
                </p>
              </div>
            </div>
          </div>

          {/* Features check grid */}
          <div className="bg-white border border-gray-150 rounded-2xl p-5 shadow-2xs space-y-3">
            <h3 className="text-base font-semibold text-gray-900 border-b border-gray-50 pb-2">Property Features</h3>
            <div className="grid grid-cols-2 sm:grid-cols-3 gap-3">
              {property.features.map((feat, idx) => (
                <div key={idx} className="flex items-center gap-2 text-xs text-gray-700 bg-gray-50 p-2.5 rounded-lg border border-gray-100 font-medium">
                  <Check className="h-4 w-4 text-teal-650 shrink-0" />
                  <span>{feat}</span>
                </div>
              ))}
            </div>
          </div>
        </div>

        {/* Sidebar - Trust score, WhatsApp Direct actions and forms */}
        <div className="space-y-6">
          {/* Owner Identity Summary */}
          <div className="bg-white border border-gray-150 rounded-2xl p-5 shadow-2xs space-y-4">
            <div className="flex items-center gap-2">
              <div className="h-10 w-10 rounded-full bg-teal-50 flex items-center justify-center text-teal-900 font-semibold border border-teal-100">
                <UserCircle className="h-6 w-6" />
              </div>
              <div className="space-y-0.5">
                <span className="text-[9px] uppercase font-bold text-teal-750">
                  {property.verifiedOwner ? 'Verified direct owner' : 'Owner verification pending'}
                </span>
                <p className="text-xs font-bold text-gray-900">{property.ownerName}</p>
              </div>
            </div>

            {hasDirectPhone ? (
              <div className="space-y-2">
                <WhatsAppButton
                  phone={property.ownerPhone}
                  label={t.whatsappContact}
                  messageText={`Hello ${property.ownerName}, I saw your property "${property.title}" on WalkEstate and completed the walkthrough. I am interested in learning more. Let me know when you are free.`}
                />
                <a
                  href={`tel:${property.ownerPhone}`}
                  className="w-full py-2 border border-gray-200 hover:bg-gray-50 text-gray-700 text-xs rounded-xl font-medium text-center block transition-colors shadow-2xs"
                >
                  {t.callContact}: {property.ownerPhone}
                </a>
              </div>
            ) : (
              <p className="rounded-xl border border-amber-100 bg-amber-50 p-3 text-[10px] leading-5 text-amber-800">
                Direct contact is hidden until the owner completes phone verification. Use the private enquiry form below.
              </p>
            )}
          </div>

          {/* Detailed Trust Score Panel */}
          <div className="bg-teal-950 text-teal-50 rounded-2xl p-5 shadow-sm space-y-4 border border-teal-900">
            <div className="space-y-1">
              <span className="text-[10px] text-teal-300 font-mono uppercase font-bold tracking-wider">{t.trustScore}</span>
              <div className="flex items-baseline gap-2">
                <span className="text-3xl font-bold font-mono text-white">{property.trustScore}%</span>
                <span className="text-xs text-teal-200 font-semibold">
                  {property.trustScore >= 90
                    ? 'Outstanding trust'
                    : property.trustScore >= 70
                      ? 'High trust'
                      : property.trustScore >= 50
                        ? 'Moderate trust'
                        : 'Limited verification'}
                </span>
              </div>
              <p className="text-[10px] text-teal-200/70 leading-relaxed font-sans mt-1">
                Calculated live based on Sri Lankan statutory document uploads and phone verification check stages.
              </p>
            </div>

            {/* Checklist */}
            <div className="space-y-2 border-t border-teal-900/60 pt-3 text-[11px]">
              <div className="flex items-center justify-between text-teal-100">
                <span className="flex items-center gap-1.5 font-sans">
                  {hasDirectPhone && property.verifiedOwner
                    ? <Check className="h-3.5 w-3.5 text-teal-400" />
                    : <span className="h-1.5 w-1.5 bg-amber-400 rounded-full inline-block ml-1" />}
                  Phone check
                </span>
                <span className={hasDirectPhone && property.verifiedOwner ? 'font-semibold text-teal-300' : 'text-amber-300 font-medium'}>
                  {hasDirectPhone && property.verifiedOwner ? 'Verified' : 'Not supplied'}
                </span>
              </div>

              <div className="flex items-center justify-between text-teal-100">
                <span className="flex items-center gap-1.5">
                  {property.documents.nicUploaded
                    ? <Check className="h-3.5 w-3.5 text-teal-400" />
                    : <span className="h-1.5 w-1.5 bg-amber-400 rounded-full inline-block ml-1" />}
                  Identity document
                </span>
                <span className={property.documents.nicUploaded ? 'font-semibold text-teal-300' : 'text-amber-300 font-medium'}>
                  {property.documents.nicUploaded ? 'Supplied' : 'Not supplied'}
                </span>
              </div>

              <div className="flex items-center justify-between text-teal-100">
                <span className="flex items-center gap-1.5">
                  {property.documents.deedUploaded ? (
                    <Check className="h-3.5 w-3.5 text-teal-400" />
                  ) : (
                    <span className="h-1.5 w-1.5 bg-amber-400 rounded-full inline-block ml-1"></span>
                  )}
                  Deed Uploaded (ඔප්පුව)
                </span>
                <span className={property.documents.deedUploaded ? 'font-semibold text-teal-300' : 'text-amber-300 font-medium'}>
                  {property.documents.deedUploaded ? 'Supplied' : 'Awaiting Check'}
                </span>
              </div>

              <div className="flex items-center justify-between text-teal-100">
                <span className="flex items-center gap-1.5">
                  {property.documents.surveyPlanUploaded ? (
                    <Check className="h-3.5 w-3.5 text-teal-400" />
                  ) : (
                    <span className="h-1.5 w-1.5 bg-amber-400 rounded-full inline-block ml-1"></span>
                  )}
                  Survey Plan (පිඹුර)
                </span>
                <span className={property.documents.surveyPlanUploaded ? 'font-semibold text-teal-300' : 'text-amber-300 font-medium'}>
                  {property.documents.surveyPlanUploaded ? 'Supplied' : 'Awaiting Check'}
                </span>
              </div>

              <div className="flex items-center justify-between text-teal-100">
                <span className="flex items-center gap-1.5">
                  {property.lawyerReviewed ? (
                    <Check className="h-3.5 w-3.5 text-teal-400" />
                  ) : (
                    <span className="h-1.5 w-1.5 bg-amber-400 rounded-full inline-block ml-1"></span>
                  )}
                  {t.lawyerApproved}
                </span>
                <span className={property.lawyerReviewed ? 'font-semibold text-teal-300' : 'text-amber-300 font-medium'}>
                  {property.lawyerReviewed ? 'Yes (Certified)' : 'Not Registered'}
                </span>
              </div>
            </div>
          </div>

          {/* Direct Lead Send / Visit Scheduler Form */}
          <div className="bg-white border border-gray-150 rounded-2xl p-5 shadow-2xs space-y-4">
            <h4 className="font-semibold text-gray-900 flex items-center gap-1 pb-2 border-b border-gray-50 text-sm">
              <Calendar className="h-4 w-4 text-teal-650" />
              Schedule Visit or Message
            </h4>

            {formSubmitted ? (
              <div className="bg-teal-50 border border-teal-200 text-teal-800 p-4 rounded-xl text-center space-y-1">
                <p className="text-xs font-bold font-sans">Contact Lead Registered!</p>
                <p className="text-[10px] text-teal-700 leading-relaxed font-sans">
                  Your message was saved directly into {property.ownerName}'s private WalkEstate dashboard workspace. They will call you shortly.
                </p>
              </div>
            ) : visitSuccess ? (
              <div className="bg-emerald-50 border border-emerald-200 text-emerald-800 p-4 rounded-xl text-center space-y-1">
                <p className="text-xs font-bold font-sans">Visit Schedule Proposed!</p>
                <p className="text-[10px] text-emerald-700 leading-relaxed font-sans">
                  Proposed slot ({visitDate} {visitTime}) is synced to owner's leads hub. We advised them to contact you on whatsapp for unit confirmation.
                </p>
              </div>
            ) : (
              <form onSubmit={handleContactSubmit} className="space-y-3 text-xs">
                <div className="space-y-1">
                  <label className="text-gray-500 font-medium">Your Name *</label>
                  <input
                    type="text"
                    required
                    value={leadName}
                    onChange={e => setLeadName(e.target.value)}
                    className="w-full text-xs p-2 border border-gray-200 rounded-lg focus:ring-1 focus:ring-teal-500"
                    placeholder="E.g. Asela Perera"
                  />
                </div>

                <div className="space-y-1">
                  <label className="text-gray-500 font-medium">Your WhatsApp/Phone *</label>
                  <input
                    type="tel"
                    required
                    value={leadPhone}
                    onChange={e => setLeadPhone(e.target.value)}
                    className="w-full text-xs p-2 border border-gray-200 rounded-lg focus:ring-1 focus:ring-teal-500 font-mono"
                    placeholder="E.g. 077 123 4567"
                  />
                </div>

                <div className="space-y-1">
                  <label className="text-gray-500 font-medium">Email (Optional)</label>
                  <input
                    type="email"
                    value={leadEmail}
                    onChange={e => setLeadEmail(e.target.value)}
                    className="w-full text-xs p-2 border border-gray-200 rounded-lg focus:ring-1 focus:ring-teal-500 font-mono"
                    placeholder="asela@gmail.com"
                  />
                </div>

                <div className="space-y-1">
                  <label className="text-gray-500 font-medium">Private Message</label>
                  <textarea
                    rows={3}
                    value={leadMessage}
                    onChange={e => setLeadMessage(e.target.value)}
                    className="w-full text-xs p-2 border border-gray-200 rounded-lg focus:ring-1 focus:ring-teal-500 leading-relaxed"
                  />
                </div>

                {/* Sub-form fields for visit date if interested */}
                <div className="pt-2 border-t border-gray-900/5 space-y-2 grid grid-cols-2 gap-2">
                  <div className="col-span-2 text-[10px] text-gray-400 font-medium">Optional: Propose physical on-site stroll slot</div>
                  <div className="space-y-1">
                    <input
                      type="date"
                      value={visitDate}
                      onChange={e => setVisitDate(e.target.value)}
                      className="w-full text-xs p-1.5 border border-gray-200 rounded-lg focus:ring-1 focus:ring-teal-500 font-sans"
                    />
                  </div>
                  <div className="space-y-1">
                    <input
                      type="time"
                      value={visitTime}
                      onChange={e => setVisitTime(e.target.value)}
                      className="w-full text-xs p-1.5 border border-gray-200 rounded-lg focus:ring-1 focus:ring-teal-500 font-sans"
                    />
                  </div>
                </div>

                <div className="grid grid-cols-2 gap-2 pt-2">
                  <button
                    type="submit"
                    className="bg-gray-900 hover:bg-gray-800 text-white font-semibold py-2 rounded-lg text-center cursor-pointer transition-colors"
                  >
                    Send Message
                  </button>
                  <button
                    type="button"
                    onClick={handleVisitSchedule}
                    disabled={!visitDate || !visitTime || !leadName || !leadPhone}
                    className="bg-teal-650 hover:bg-teal-700 disabled:bg-gray-105 disabled:text-gray-400 disabled:cursor-not-allowed text-white font-bold py-2 rounded-lg text-center transition-colors"
                  >
                    Propose Visit
                  </button>
                </div>
              </form>
            )}
          </div>
        </div>
      </div>

      {/* Similar Properties Footer section */}
      {similarProperties.length > 0 && (
        <section className="space-y-4 pt-4 border-t border-gray-150">
          <h3 className="text-base font-display font-medium text-gray-950">{t.similarProperties}</h3>
          
          <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
            {similarProperties.map(prop => (
              <div 
                key={prop.id}
                onClick={() => onNavigateToDetails(prop.id)}
                className="bg-white border border-gray-100 hover:shadow-md p-3.5 rounded-xl cursor-pointer flex flex-col justify-between group transition-all"
              >
                <div className="space-y-2">
                  <div className="h-32 rounded-lg overflow-hidden bg-gray-50 relative">
                    <img src={prop.images[0]} alt={prop.title} referrerPolicy="no-referrer" className="w-[100%] h-full object-cover" />
                    {prop.walkTourEnabled && (
                      <span className="absolute top-1.5 left-1.5 bg-indigo-600 text-white text-[8px] font-bold px-1.5 py-0.5 rounded-full shadow-xs">
                        {prop.walkTourManifestUrl ? 'AI 360° Street View' : 'AI Tour'}
                      </span>
                    )}
                  </div>
                  <h4 className="font-semibold text-gray-900 text-xs sm:text-sm truncate group-hover:text-teal-600 transition-colors">
                    {prop.title}
                  </h4>
                  <p className="text-[11px] text-gray-500 flex items-center gap-0.5">
                    <MapPin className="h-3 w-3 text-rose-500" /> {prop.location.city}
                  </p>
                </div>
                <div className="pt-2 border-t border-gray-50 flex items-center justify-between">
                  <span className="text-[11px] font-mono font-bold text-teal-800">{formatLKR(prop.priceLKR)}</span>
                  <span className="text-[9px] text-gray-400">{prop.type}</span>
                </div>
              </div>
            ))}
          </div>
        </section>
      )}
    </div>
  );
};
