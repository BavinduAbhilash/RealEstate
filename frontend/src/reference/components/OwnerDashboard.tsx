import React, { useState } from 'react';
import { 
  Building, UserCheck, Video, HelpCircle, ArrowRight, CheckCircle, 
  Clock, Award, MessageSquare, AlertTriangle, Play, Check, Plus, 
  MapPin, Image, Trash2, ShieldCheck, Compass, DollarSign, Settings,
  CreditCard, ChevronRight, FileText, Smartphone, RefreshCw
} from 'lucide-react';
import { PropertyListing, TourJob, Lead, PlatformPayment, PropertyType, TourJobStatus, LeadStatus } from '../types';
import { 
  PriceTag, TrustBadge, AIWalkableTourBadge, VerificationStatusCard, 
  UploadDropzone, ProcessingTimeline, PaymentSummaryCard, LeadCard, 
  WhatsAppButton, formatLKR, EmptyState 
} from './SharedComponents';

interface OwnerDashboardProps {
  ownerId: string;
  listings: PropertyListing[];
  tourJobs: TourJob[];
  leads: Lead[];
  payments: PlatformPayment[];
  onAddListing: (newListing: PropertyListing) => void;
  onUpdateListingStatus: (id: string, status: 'Pending' | 'Approved' | 'Rejected' | 'Live') => void;
  onAddTourJob: (newJob: TourJob) => void;
  onUpdateTourJob: (id: string, status: TourJobStatus, progress: number, error?: string) => void;
  onUpdateLeadStatus: (leadId: string, status: LeadStatus) => void;
  onSaveLeadNotes: (leadId: string, notes: string) => void;
  onAddPayment: (newPayment: PlatformPayment) => void;
  currentLang: 'en' | 'si' | 'ta';
}

interface CaptureAreaDraft {
  id: string;
  name: string;
  floor: string;
  videoName: string;
}

export const OwnerDashboard: React.FC<OwnerDashboardProps> = ({
  ownerId,
  listings,
  tourJobs,
  leads,
  payments,
  onAddListing,
  onUpdateListingStatus,
  onAddTourJob,
  onUpdateTourJob,
  onUpdateLeadStatus,
  onSaveLeadNotes,
  onAddPayment,
  currentLang
}) => {
  const [activeTab, setActiveTab] = useState<'dashboard' | 'listings' | 'create' | 'tours' | 'leads' | 'payments' | 'verification' | 'settings'>('dashboard');

  // WIZARD FOR CREATE LISTING
  const [wizardStep, setWizardStep] = useState(1);
  
  // Create Listing inputs
  const [title, setTitle] = useState('');
  const [type, setType] = useState<PropertyType>('House');
  const [saleOrRent, setSaleOrRent] = useState<'Sale' | 'Rent'>('Sale');
  const [price, setPrice] = useState('35000000');
  const [description, setDescription] = useState('');
  
  // Location
  const [province, setProvince] = useState('Western');
  const [district, setDistrict] = useState('Colombo');
  const [city, setCity] = useState('Malabe');
  const [area, setArea] = useState('Thalahena');
  const [exactAddress, setExactAddress] = useState('42/12, Orchid Lane, Malabe');
  const [isPublicAddress, setIsPublicAddress] = useState(false);

  // Specs
  const [bedrooms, setBedrooms] = useState('4');
  const [bathrooms, setBathrooms] = useState('3');
  const [floorArea, setFloorArea] = useState('2400');
  const [landSize, setLandSize] = useState('10');
  const [parking, setParking] = useState('2');
  const [floors, setFloors] = useState('2');
  const [furnished, setFurnished] = useState<'Furnished' | 'Unfurnished' | 'Semi-Furnished'>('Semi-Furnished');
  const [selectedFeatures, setSelectedFeatures] = useState<string[]>(['CCTV Security', 'Hot Water']);

  const availableFeatures = ['Solar Power System', 'CCTV Security', 'Rooftop Lounge', 'Indoor Courtyard', 'Hot Water', 'Maid Room', 'Garden / Lawn', 'Three-Phase Power', 'Swimming Pool', 'Backup Generator'];

  // Photos & Media
  const [uploadedPhotos, setUploadedPhotos] = useState<string[]>([
    'https://images.unsplash.com/photo-1600585154340-be6161a56a0c?auto=format&fit=crop&w=600&q=80'
  ]);
  const [uploadedVideoName, setUploadedVideoName] = useState('');
  const [captureAreas, setCaptureAreas] = useState<CaptureAreaDraft[]>([
    { id: 'capture-living', name: 'Living / main room', floor: '1', videoName: '' },
    { id: 'capture-separate', name: 'Separate room', floor: '1', videoName: '' }
  ]);
  
  // Docs
  const [nicUploaded, setNicUploaded] = useState(false);
  const [deedUploaded, setDeedUploaded] = useState(false);
  const [surveyUploaded, setSurveyUploaded] = useState(false);
  const [utilityUploaded, setUtilityUploaded] = useState(false);

  // Tour payments checkout simulation
  const [checkoutSimulated, setCheckoutSimulated] = useState(false);
  const [payingJobId, setPayingJobId] = useState<string | null>(null);

  // Filter lists relating to this owner specifically
  const ownerListings = listings.filter(l => l.ownerId === ownerId);
  const ownerTourJobs = tourJobs.filter(j => j.ownerId === ownerId);
  const ownerLeads = leads; // For simplicity we assume these leads relate to owner properties
  const ownerPayments = payments.filter(p => p.ownerId === ownerId);

  // Features check triggers
  const handleToggleFeature = (feat: string) => {
    setSelectedFeatures(prev => 
      prev.includes(feat) ? prev.filter(f => f !== feat) : [...prev, feat]
    );
  };

  const updateCaptureArea = (id: string, updates: Partial<CaptureAreaDraft>) => {
    setCaptureAreas(current => current.map(captureArea => (
      captureArea.id === id ? { ...captureArea, ...updates } : captureArea
    )));
  };

  const addCaptureArea = () => {
    setCaptureAreas(current => [
      ...current,
      { id: `capture-${Date.now()}`, name: '', floor: '1', videoName: '' }
    ]);
  };

  // Triggering new listing submission
  const handleSubmitListing = () => {
    const listingId = `prop-${Date.now()}`;
    const newListing: PropertyListing = {
      id: listingId,
      title: title || 'New Sri Lankan Property',
      description: description || 'No core descriptions uploaded yet.',
      priceLKR: Number(price) || 25000000,
      type,
      saleOrRent,
      location: { province, district, city, area, exactAddress, isPublicAddress },
      bedrooms: type !== 'Land' ? Number(bedrooms) : undefined,
      bathrooms: type !== 'Land' ? Number(bathrooms) : undefined,
      floorAreaSqFt: type !== 'Land' ? Number(floorArea) : undefined,
      landSizePerches: Number(landSize) || 10,
      parkingSpaces: type !== 'Land' ? Number(parking) : undefined,
      floorsCount: type !== 'Land' ? Number(floors) : undefined,
      furnishedStatus: furnished,
      features: selectedFeatures,
      images: uploadedPhotos.length > 0 ? uploadedPhotos : ['https://images.unsplash.com/photo-1512917774080-9991f1c4c750?auto=format&fit=crop&w=600&q=80'],
      videoUrl: uploadedVideoName ? 'https://assets.mixkit.co/videos/preview/mixkit-walking-through-a-bright-modern-living-room-41660-large.mp4' : undefined,
      walkTourEnabled: false, // Turn true when tour is generated
      verifiedOwner: nicUploaded && deedUploaded,
      trustScore: (nicUploaded ? 25 : 0) + (deedUploaded ? 25 : 0) + (surveyUploaded ? 20 : 0) + (utilityUploaded ? 15 : 0) + (uploadedVideoName ? 15 : 0),
      documents: {
        nicUploaded,
        deedUploaded,
        surveyPlanUploaded: surveyUploaded,
        utilityBillUploaded: utilityUploaded
      },
      status: 'Pending',
      ownerId,
      ownerName: 'Mr. Rohan de Silva',
      ownerPhone: '+94 77 123 4567',
      ownerEmail: 'rohandesilva@gmail.com'
    };

    onAddListing(newListing);

    // If walk video is uploaded, generate corresponding tour job automaticaly!
    if (uploadedVideoName) {
      const jobId = `job-${Date.now()}`;
      const newJob: TourJob = {
        id: jobId,
        propertyId: listingId,
        propertyTitle: title || 'New Sri Lankan Property',
        ownerId,
        ownerName: 'Mr. Rohan de Silva',
        status: 'Payment Required',
        progressPercentage: 10,
        provider: 'WalkEstate AI Eng v1.2',
        paymentStatus: 'Unpaid',
        createdAt: new Date().toISOString().substring(0, 16).replace('T', ' ')
      };
      onAddTourJob(newJob);
    }

    // Reset wizard states
    setWizardStep(1);
    setTitle('');
    setDescription('');
    setUploadedVideoName('');
    setCaptureAreas([
      { id: 'capture-living', name: 'Living / main room', floor: '1', videoName: '' },
      { id: 'capture-separate', name: 'Separate room', floor: '1', videoName: '' }
    ]);
    setActiveTab('listings');

    // Simulate Admin Auto-approving listing for easier UX in prototype
    setTimeout(() => {
      onUpdateListingStatus(listingId, 'Approved');
    }, 15000);
  };

  // Handle tour job payment simulator
  const handleTriggerCheckout = (jobId: string) => {
    setPayingJobId(jobId);
    setCheckoutSimulated(true);
  };

  const handleCompleteMockCheckout = (provider: 'PayHere' | 'WEBXPAY') => {
    if (!payingJobId) return;

    const matchedJob = tourJobs.find(j => j.id === payingJobId);
    if (!matchedJob) return;

    // 1. Log Payment order
    const pId = `pay-${Date.now()}`;
    const newPayment: PlatformPayment = {
      id: pId,
      ownerId,
      ownerName: 'Mr. Rohan de Silva',
      listingId: matchedJob.propertyId,
      listingTitle: matchedJob.propertyTitle,
      purpose: 'AI Tour Generation',
      amountLKR: 14500,
      provider,
      status: 'Completed',
      date: new Date().toISOString().substring(0, 16).replace('T', ' ')
    };
    onAddPayment(newPayment);

    // 2. Advance job pipeline
    onUpdateTourJob(payingJobId, 'Creating 3D Model', 45);

    setCheckoutSimulated(false);
    setPayingJobId(null);
    setActiveTab('tours');

    // Simulate progress updates so user watches the AI model compile in real-time!
    setTimeout(() => {
      onUpdateTourJob(payingJobId, 'Generating Walking Points', 75);
    }, 10000);

    setTimeout(() => {
      onUpdateTourJob(payingJobId, 'Published', 100);
    }, 20000);
  };

  return (
    <div className="walk-owner flex flex-col lg:flex-row gap-6">
      {/* LEFT DASH NAV RAIL */}
      <aside className="lg:w-60 shrink-0 bg-white border border-gray-100 rounded-2xl p-4 shadow-2xs space-y-2 flex flex-row lg:flex-col overflow-x-auto lg:overflow-x-visible">
        <button
          onClick={() => setActiveTab('dashboard')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap ${
            activeTab === 'dashboard' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <Building className="h-4 w-4" />
          <span>Overview</span>
        </button>

        <button
          onClick={() => setActiveTab('listings')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap ${
            activeTab === 'listings' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <Building className="h-4 w-4" />
          <span>My Listings ({ownerListings.length})</span>
        </button>

        <button
          onClick={() => {
            setActiveTab('create');
            setWizardStep(1);
          }}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap ${
            activeTab === 'create' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <Plus className="h-4 w-4 text-emerald-505" />
          <span>Create Listing</span>
        </button>

        <button
          onClick={() => setActiveTab('tours')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap ${
            activeTab === 'tours' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <Video className="h-4 w-4" />
          <span>AI Tour Jobs ({ownerTourJobs.length})</span>
        </button>

        <button
          onClick={() => setActiveTab('leads')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap ${
            activeTab === 'leads' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <MessageSquare className="h-4 w-4" />
          <span>Buyer Leads ({ownerLeads.length})</span>
        </button>

        <button
          onClick={() => setActiveTab('payments')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap ${
            activeTab === 'payments' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <DollarSign className="h-4 w-4" />
          <span>Payments ({ownerPayments.length})</span>
        </button>

        <button
          onClick={() => setActiveTab('verification')}
          className={`flex items-center gap-2 px-3 py-2 text-xs font-semibold rounded-xl w-full text-left whitespace-nowrap ${
            activeTab === 'verification' ? 'bg-teal-600 text-white shadow-xs' : 'text-gray-600 hover:bg-gray-50'
          }`}
        >
          <UserCheck className="h-4 w-4" />
          <span>Doc Verification</span>
        </button>
      </aside>

      {/* RIGHT SIDE WORKSPACE */}
      <main className="flex-1 bg-white border border-gray-100 rounded-2xl p-6 shadow-2xs">
        {/* CHECKOUT SIMULAR IF TRIGGERED */}
        {checkoutSimulated && payingJobId && (
          <div className="space-y-6">
            <div className="flex justify-between items-center border-b border-gray-150 pb-3">
              <h3 className="font-semibold text-gray-900 flex items-center gap-1">
                <CreditCard className="h-5 w-5 text-teal-600" /> Platform Services Checkout
              </h3>
              <button 
                onClick={() => setCheckoutSimulated(false)}
                className="text-xs text-gray-400 hover:text-gray-900 font-semibold"
              >
                Cancel Checkout
              </button>
            </div>

            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <div className="md:col-span-2 space-y-4">
                <div className="bg-teal-50 text-teal-900 p-4 rounded-xl space-y-1 border border-teal-100 text-xs">
                  <p className="font-bold">What is AI Stroll compilation fee?</p>
                  <p className="leading-relaxed text-gray-600 font-sans">
                    We charge a single fixed cost of <strong>Rs. 14,500 One-off</strong> to process your walkthrough video. Our AI pipelines reconstruct spatial meshes, check blur ratios, place clicking arrow navigation anchors, and publish high-performance widgets. No additional fees.
                  </p>
                </div>

                <div className="bg-gray-50 p-4 rounded-xl border border-gray-150 space-y-2 text-xs font-sans">
                  <p className="font-bold text-gray-950 uppercase text-[10px]">Merchant Recital details</p>
                  <p>WalkEstate Sri Lanka (Private) Ltd. registered under local company registry guidelines.</p>
                  <p>Contact Support: info@walkestate.lk</p>
                </div>
              </div>

              <div>
                <PaymentSummaryCard 
                  items={[{ name: 'AI Walkable Tour Compilation (1 Room layout bundle)', price: 14500 }]}
                  onPayTriggered={handleCompleteMockCheckout}
                />
              </div>
            </div>
          </div>
        )}

        {/* 1. OVERVIEW SCREEN */}
        {!checkoutSimulated && activeTab === 'dashboard' && (
          <div className="space-y-6">
            <div className="space-y-1">
              <p className="text-[10px] uppercase font-mono font-bold tracking-wider text-teal-650">Subscribers Account workspace</p>
              <h2 className="text-xl font-display font-semibold text-gray-950">Welcome Back, Rohan</h2>
            </div>

            {/* Quick stats grid */}
            <div className="grid grid-cols-2 md:grid-cols-4 gap-4">
              <div className="p-4 bg-gray-50 rounded-xl border border-gray-100 space-y-1 text-center">
                <span className="text-[10px] text-gray-400 uppercase font-medium">Total registered</span>
                <p className="text-xl font-bold text-gray-900">{ownerListings.length}</p>
              </div>

              <div className="p-4 bg-teal-50 rounded-xl border border-teal-100/50 space-y-1 text-center text-teal-800">
                <span className="text-[10px] text-teal-600 uppercase font-medium font-sans">Active Live listings</span>
                <p className="text-xl font-bold text-teal-900">{ownerListings.filter(l => l.status === 'Live').length}</p>
              </div>

              <div className="p-4 bg-indigo-50 rounded-xl border border-indigo-100/50 space-y-1 text-center text-indigo-800">
                <span className="text-[10px] text-indigo-650 uppercase font-medium">Tours Compiled</span>
                <p className="text-xl font-bold text-indigo-900">{ownerListings.filter(l => l.walkTourEnabled).length}</p>
              </div>

              <div className="p-4 bg-amber-50 rounded-xl border border-amber-100/50 space-y-1 text-center text-amber-800">
                <span className="text-[10px] text-amber-650 uppercase font-medium">Leads Inbound</span>
                <p className="text-xl font-bold text-amber-900 font-mono">{ownerLeads.length}</p>
              </div>
            </div>

            {/* Verification progress bar */}
            <div className="bg-linear-to-r from-teal-900 to-indigo-950 text-white rounded-2xl p-5 border border-teal-800 flex flex-col sm:flex-row justify-between items-center gap-4">
              <div className="space-y-1 text-center sm:text-left">
                <p className="text-sm font-semibold flex items-center justify-center sm:justify-start gap-1.5 text-teal-200">
                  <Award className="h-4 w-4 text-teal-400" /> Unlock "Checked Owner" status (Verified)
                </p>
                <p className="text-xs text-teal-200/70 leading-relaxed font-sans max-w-lg">
                  Submit photos of your Sri Lankan NIC and deed drafts. Verified profiles gain 3.4x more daily buyer WhatsApp inquiries!
                </p>
              </div>
              <button
                onClick={() => setActiveTab('verification')}
                className="bg-teal-500 hover:bg-teal-400 text-white text-xs font-semibold px-4 py-2 rounded-xl transition-colors shrink-0"
              >
                Upload Verify Docs
              </button>
            </div>

            {/* Recents list */}
            <div className="space-y-3">
              <h3 className="text-sm font-bold text-gray-900 flex items-center gap-1 border-b border-gray-50 pb-2">
                Recent Leads Inquiries
              </h3>
              {ownerLeads.slice(0, 2).map(lead => (
                <LeadCard 
                  key={lead.id} 
                  lead={lead} 
                  onStatusChange={onUpdateLeadStatus}
                  onSaveNotes={onSaveLeadNotes}
                />
              ))}
            </div>
          </div>
        )}

        {/* 2. MY LISTINGS TAB */}
        {!checkoutSimulated && activeTab === 'listings' && (
          <div className="space-y-4">
            <div className="flex justify-between items-center border-b border-gray-100 pb-3">
              <h3 className="font-semibold text-gray-900 text-sm">Your Registered Properties</h3>
              <button
                onClick={() => {
                  setActiveTab('create');
                  setWizardStep(1);
                }}
                className="bg-teal-605 text-teal-800 hover:bg-teal-100 border border-teal-200 px-3 py-1.5 rounded-lg text-xs font-bold flex items-center gap-1 cursor-pointer"
              >
                <Plus className="h-4 w-4" /> Add Property
              </button>
            </div>

            {ownerListings.length === 0 ? (
              <EmptyState 
                title="No properties online yet"
                desc="Post your first Sri Lankan house, land, or commercial lot today. Bypasses intermediate commissions entirely."
                buttonLabel="List New Property"
                onAction={() => setActiveTab('create')}
              />
            ) : (
              <div className="space-y-4">
                {ownerListings.map(lst => (
                  <div key={lst.id} className="border border-gray-100 rounded-xl p-4 flex flex-col sm:flex-row justify-between gap-4 items-stretch sm:items-center">
                    <div className="flex items-center gap-3">
                      <div className="h-16 w-20 rounded bg-gray-50 overflow-hidden shrink-0">
                        <img src={lst.images[0]} alt={lst.title} referrerPolicy="no-referrer" className="w-[100%] h-full object-cover" />
                      </div>
                      <div className="space-y-1">
                        <h4 className="text-xs sm:text-sm font-semibold text-gray-900 truncate max-w-sm sm:max-w-md">{lst.title}</h4>
                        <div className="flex items-center gap-2 flex-wrap">
                          <PriceTag amount={lst.priceLKR} />
                          <span className={`px-2 py-0.2 rounded text-[9px] font-bold ${
                            lst.status === 'Live' ? 'bg-teal-50 text-teal-700' : 'bg-amber-50 text-amber-700'
                          }`}>
                            {lst.status}
                          </span>
                        </div>
                      </div>
                    </div>

                    <div className="flex gap-2 justify-end">
                      {lst.walkTourEnabled ? (
                        <span className="text-[10px] bg-indigo-50 border border-indigo-150 text-indigo-700 px-2.5 py-1.5 rounded-xl font-bold flex items-center gap-1">
                          <Check className="h-3 w-3" /> Tour Published
                        </span>
                      ) : lst.videoUrl ? (
                        <button
                          onClick={() => {
                            // Find corresponding tour job
                            const job = ownerTourJobs.find(j => j.propertyId === lst.id);
                            if (job) {
                              handleTriggerCheckout(job.id);
                            } else {
                              setActiveTab('tours');
                            }
                          }}
                          className="bg-indigo-600 hover:bg-indigo-700 text-white text-[10px] px-3 py-1.5 rounded-xl font-semibold transition-colors"
                        >
                          Start AI Tour (Unpaid)
                        </button>
                      ) : (
                        <button
                          onClick={() => {
                            setActiveTab('create');
                            setWizardStep(5); // Jump straight to video stage for this listing
                            setTitle(lst.title);
                            setPrice(lst.priceLKR.toString());
                          }}
                          className="bg-gray-100 hover:bg-teal-50 hover:text-teal-900 text-gray-700 text-[10px] px-3 py-1.5 rounded-xl font-semibold transition-all"
                        >
                          Upload Walkthrough Video
                        </button>
                      )}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* 3. CREATE LISTING WIZARD */}
        {!checkoutSimulated && activeTab === 'create' && (
          <div className="space-y-6">
            {/* Header step guide */}
            <div className="flex justify-between items-center border-b border-gray-100 pb-3">
              <div>
                <span className="text-[9px] font-bold text-gray-400 uppercase tracking-widest">Post Property Wizard</span>
                <h3 className="font-semibold text-gray-900 text-sm">Step {wizardStep} of 7: {
                  wizardStep === 1 ? 'Basic details' :
                  wizardStep === 2 ? 'Location coordinates' :
                  wizardStep === 3 ? 'Property specs' :
                  wizardStep === 4 ? 'Photos & Media' :
                  wizardStep === 5 ? 'Video specifications' :
                  wizardStep === 6 ? 'Identity check documents' : 'Review & publish'
                }</h3>
              </div>

              {/* Progress bar */}
              <div className="w-24 bg-gray-100 h-1.5 rounded-full overflow-hidden">
                <div className="bg-teal-600 h-1.5 transition-all" style={{ width: `${(wizardStep / 7) * 100}%` }}></div>
              </div>
            </div>

            {/* STEP 1: BASIC DETAILS */}
            {wizardStep === 1 && (
              <div className="space-y-4 text-xs">
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Property Title / Heading *</label>
                    <input 
                      type="text"
                      className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs"
                      placeholder="E.g. Modern Architecture 4-Bedroom House in Malabe"
                      value={title}
                      onChange={e => setTitle(e.target.value)}
                    />
                  </div>

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Property Category *</label>
                    <select
                      className="w-full p-2 border border-gray-200 bg-white rounded-lg text-xs"
                      value={type}
                      onChange={e => setType(e.target.value as PropertyType)}
                    >
                      <option value="House">House / Villa</option>
                      <option value="Apartment">Apartment / Penthouse</option>
                      <option value="Land">Bare Land Plot</option>
                      <option value="Commercial">Commercial / Office Hub</option>
                    </select>
                  </div>

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Listing Mode *</label>
                    <div className="flex gap-2">
                      <button
                        type="button"
                        onClick={() => setSaleOrRent('Sale')}
                        className={`flex-1 text-center py-2 rounded-lg font-medium border ${
                          saleOrRent === 'Sale' ? 'bg-teal-50 border-teal-300 text-teal-800' : 'bg-gray-50 text-gray-600 border-transparent'
                        }`}
                      >
                        For Immediate Sale
                      </button>
                      <button
                        type="button"
                        onClick={() => setSaleOrRent('Rent')}
                        className={`flex-1 text-center py-2 rounded-lg font-medium border ${
                          saleOrRent === 'Rent' ? 'bg-teal-50 border-teal-300 text-teal-800' : 'bg-gray-50 text-gray-600 border-transparent'
                        }`}
                      >
                        For Rent
                      </button>
                    </div>
                  </div>

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Target Price in LKR *</label>
                    <input 
                      type="number"
                      className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs font-mono font-bold"
                      placeholder="E.g. 35000000"
                      value={price}
                      onChange={e => setPrice(e.target.value)}
                    />
                    <p className="text-[10px] text-teal-650 font-bold">Equivalent to: {formatLKR(Number(price || '0'))}</p>
                  </div>
                </div>

                <div className="space-y-1 pt-2">
                  <label className="text-gray-500 font-semibold block">Public Description *</label>
                  <textarea 
                    rows={4}
                    className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs leading-relaxed"
                    placeholder="Highlight core attributes, distance to main bypass hubs (highway access), compound wall layouts, tree variety, tap line specifications..."
                    value={description}
                    onChange={e => setDescription(e.target.value)}
                  />
                </div>
              </div>
            )}

            {/* STEP 2: LOCATION */}
            {wizardStep === 2 && (
              <div className="space-y-4 text-xs">
                <div className="grid grid-cols-1 sm:grid-cols-2 gap-4">
                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Sri Lankan Province *</label>
                    <input 
                      type="text"
                      className="w-full p-2 border border-gray-250 bg-gray-50 rounded-lg text-xs"
                      value={province}
                      onChange={e => setProvince(e.target.value)}
                    />
                  </div>

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">District *</label>
                    <input 
                      type="text"
                      className="w-full p-2 border border-gray-250 bg-gray-50 rounded-lg text-xs"
                      value={district}
                      onChange={e => setDistrict(e.target.value)}
                    />
                  </div>

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">City / Suburb *</label>
                    <input 
                      type="text"
                      className="w-full p-2 border border-gray-250 bg-gray-50 rounded-lg text-xs"
                      value={city}
                      onChange={e => setCity(e.target.value)}
                    />
                  </div>

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Specific Area / Landmarks</label>
                    <input 
                      type="text"
                      className="w-full p-2 border border-gray-250 bg-gray-50 rounded-lg text-xs"
                      placeholder="E.g. Thalahena Lake walkway"
                      value={area}
                      onChange={e => setArea(e.target.value)}
                    />
                  </div>
                </div>

                <div className="space-y-1.5 pt-2 border-t border-gray-50">
                  <label className="text-gray-500 font-semibold block">Exact Private Address (Hidden until verification) *</label>
                  <input 
                    type="text"
                    className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs"
                    value={exactAddress}
                    onChange={e => setExactAddress(e.target.value)}
                  />
                  <div className="flex items-center gap-2 mt-1">
                    <input
                      type="checkbox"
                      id="addressCheck"
                      checked={isPublicAddress}
                      onChange={e => setIsPublicAddress(e.target.checked)}
                      className="rounded"
                    />
                    <label htmlFor="addressCheck" className="text-[10px] text-gray-500">I want to make my exact house street number public immediately.</label>
                  </div>
                </div>
              </div>
            )}

            {/* STEP 3: SPECS */}
            {wizardStep === 3 && (
              <div className="space-y-4 text-xs">
                <div className="grid grid-cols-2 sm:grid-cols-4 gap-4">
                  {type !== 'Land' && (
                    <>
                      <div className="space-y-1">
                        <label className="text-gray-500 font-semibold block">Bedrooms count</label>
                        <input 
                          type="number"
                          className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs"
                          value={bedrooms}
                          onChange={e => setBedrooms(e.target.value)}
                        />
                      </div>

                      <div className="space-y-1">
                        <label className="text-gray-500 font-semibold block">Bathrooms count</label>
                        <input 
                          type="number"
                          className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs"
                          value={bathrooms}
                          onChange={e => setBathrooms(e.target.value)}
                        />
                      </div>

                      <div className="space-y-1">
                        <label className="text-gray-500 font-semibold block">Floor Area (SqFt)</label>
                        <input 
                          type="number"
                          className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs animate-puls"
                          value={floorArea}
                          onChange={e => setFloorArea(e.target.value)}
                        />
                      </div>
                    </>
                  )}

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Land Extent (Perches)</label>
                    <input 
                      type="number"
                      className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs"
                      value={landSize}
                      onChange={e => setLandSize(e.target.value)}
                    />
                  </div>

                  {type !== 'Land' && (
                    <>
                      <div className="space-y-1">
                        <label className="text-gray-500 font-semibold block">Parking Spaces</label>
                        <input 
                          type="number"
                          className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs"
                          value={parking}
                          onChange={e => setParking(e.target.value)}
                        />
                      </div>

                      <div className="space-y-1">
                        <label className="text-gray-500 font-semibold block">Total Floors</label>
                        <input 
                          type="number"
                          className="w-full p-2 border border-gray-200 bg-gray-50 rounded-lg text-xs"
                          value={floors}
                          onChange={e => setFloors(e.target.value)}
                        />
                      </div>

                      <div className="space-y-1">
                        <label className="text-gray-500 font-semibold block">Furnishing</label>
                        <select
                          className="w-full p-2 border border-gray-200 bg-white rounded-lg text-xs"
                          value={furnished}
                          onChange={e => setFurnished(e.target.value as any)}
                        >
                          <option value="Furnished">Fully Furnished</option>
                          <option value="Unfurnished">Unfurnished</option>
                          <option value="Semi-Furnished">Semi-Furnished</option>
                        </select>
                      </div>
                    </>
                  )}
                </div>

                <div className="space-y-2 pt-2 border-t border-gray-50">
                  <label className="text-gray-500 font-semibold block">Property Features Checklist</label>
                  <div className="grid grid-cols-2 sm:grid-cols-3 gap-2 bg-gray-50 p-3.5 rounded-xl">
                    {availableFeatures.map(feat => (
                      <button
                        key={feat}
                        onClick={() => handleToggleFeature(feat)}
                        type="button"
                        className="flex items-center gap-2 text-left text-gray-700 font-medium"
                      >
                        <span className={`h-4 w-4 rounded border flex items-center justify-center p-0.5 shrink-0 ${
                          selectedFeatures.includes(feat) ? 'bg-teal-600 text-white border-teal-600' : 'bg-white border-gray-300'
                        }`}>
                          {selectedFeatures.includes(feat) && <Check className="h-3 w-3" />}
                        </span>
                        <span>{feat}</span>
                      </button>
                    ))}
                  </div>
                </div>
              </div>
            )}

            {/* STEP 4: PHOTOS */}
            {wizardStep === 4 && (
              <div className="space-y-4 text-xs">
                <p className="text-gray-500">Upload high-resolution photographs to create a primary visual carousel gallery.</p>
                <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
                  <UploadDropzone 
                    label="Drop property photos here"
                    subLabel="Recommended sizing: 1200x800px. Standard PNG, JPG format."
                    acceptTypes="image/*"
                    onUploadSimulated={(name) => {
                      setUploadedPhotos(prev => [
                        ...prev,
                        'https://images.unsplash.com/photo-1600585154340-be6161a56a0c?auto=format&fit=crop&w=600&q=80'
                      ]);
                    }}
                  />

                  <div className="space-y-1">
                    <label className="text-gray-500 font-semibold block">Uploaded Images ({uploadedPhotos.length})</label>
                    <div className="grid grid-cols-3 gap-2">
                      {uploadedPhotos.map((img, idx) => (
                        <div key={idx} className="relative h-16 bg-gray-100 rounded-lg overflow-hidden border">
                          <img src={img} alt="Uploaded sample" referrerPolicy="no-referrer" className="w-[100%] h-full object-cover" />
                        </div>
                      ))}
                    </div>
                  </div>
                </div>
              </div>
            )}

            {/* STEP 5: WALKTHROUGH VIDEO */}
            {wizardStep === 5 && (
              <div className="space-y-4 text-xs">
                <div className="bg-indigo-50 border border-indigo-200 text-indigo-900 p-4 rounded-xl space-y-1 leading-relaxed">
                  <p className="font-bold flex items-center gap-1"><Video className="h-4 w-4 text-indigo-650" /> Walkthrough Video Guidelines</p>
                  <p className="text-gray-650 font-sans">
                    Use the 0.5× ultra-wide lens and capture every declared room and floor. Short walkthrough clips are rejected because unseen areas cannot be reconstructed reliably.
                  </p>
                  <ul className="list-disc pl-4 space-y-0.5 text-gray-650 font-sans mt-2">
                    <li><strong>Three loops per room:</strong> Circle slowly while aiming centre, upward, then downward.</li>
                    <li><strong>Connected route:</strong> Keep recording through every door, hallway, landing, and staircase.</li>
                    <li><strong>Lighting:</strong> Open windows, turn on indoor ceiling and wall lights.</li>
                    <li><strong>Static scene:</strong> Ask people and pets to leave; moving subjects create ghosting.</li>
                    <li><strong>Privacy:</strong> Remove personal documents, family cards, and location-revealing material.</li>
                  </ul>
                </div>

                <div className="rounded-xl border border-amber-200 bg-amber-50 p-4 text-amber-950">
                  <p className="font-bold">New quality-first capture strategy</p>
                  <p className="mt-1 leading-relaxed text-amber-900/80">
                    Upload one detailed video for every room, then one continuous connection route through doors, halls, landings, and stairs. WalkEstate reconstructs the rooms separately and links them into one floor-by-floor tour.
                  </p>
                </div>

                <div className="space-y-3">
                  <div className="flex items-center justify-between gap-3">
                    <div>
                      <p className="font-bold text-gray-950">1. Declare and scan every area</p>
                      <p className="mt-0.5 text-[10px] text-gray-500">Record 2–4 slow minutes and three viewing loops for each room.</p>
                    </div>
                    <button type="button" onClick={addCaptureArea} className="flex items-center gap-1 rounded-lg border border-gray-200 bg-white px-3 py-2 text-[10px] font-bold text-gray-800 hover:border-teal-400">
                      <Plus className="h-3.5 w-3.5" /> Add room
                    </button>
                  </div>

                  <div className="grid grid-cols-1 gap-3 md:grid-cols-2">
                    {captureAreas.map((captureArea, index) => (
                      <div key={captureArea.id} className="rounded-xl border border-gray-200 bg-white p-3.5 shadow-2xs">
                        <div className="mb-3 flex items-center justify-between">
                          <span className="font-bold text-gray-950">Area {index + 1}</span>
                          {captureAreas.length > 1 && (
                            <button type="button" aria-label={`Remove area ${index + 1}`} onClick={() => setCaptureAreas(current => current.filter(item => item.id !== captureArea.id))} className="rounded-md p-1 text-gray-400 hover:bg-rose-50 hover:text-rose-600">
                              <Trash2 className="h-3.5 w-3.5" />
                            </button>
                          )}
                        </div>
                        <div className="grid grid-cols-[1fr_76px] gap-2">
                          <label className="space-y-1">
                            <span className="text-[10px] font-semibold text-gray-500">Room / area name</span>
                            <input value={captureArea.name} onChange={event => updateCaptureArea(captureArea.id, { name: event.target.value })} placeholder="e.g. Kitchen" className="w-full rounded-lg border border-gray-200 bg-gray-50 p-2 text-xs" />
                          </label>
                          <label className="space-y-1">
                            <span className="text-[10px] font-semibold text-gray-500">Floor</span>
                            <input type="number" min="1" value={captureArea.floor} onChange={event => updateCaptureArea(captureArea.id, { floor: event.target.value })} className="w-full rounded-lg border border-gray-200 bg-gray-50 p-2 text-xs" />
                          </label>
                        </div>
                        <label className={`relative mt-3 flex cursor-pointer items-center justify-between gap-3 rounded-lg border border-dashed p-3 ${captureArea.videoName ? 'border-emerald-300 bg-emerald-50 text-emerald-800' : 'border-gray-300 bg-gray-50 text-gray-600 hover:border-teal-400'}`}>
                          <span className="flex min-w-0 items-center gap-2">
                            {captureArea.videoName ? <CheckCircle className="h-4 w-4 shrink-0" /> : <Video className="h-4 w-4 shrink-0" />}
                            <span className="truncate text-[10px] font-semibold">{captureArea.videoName || 'Choose original room video'}</span>
                          </span>
                          <span className="shrink-0 text-[9px] font-bold uppercase">{captureArea.videoName ? 'Ready' : '2–4 min'}</span>
                          <input type="file" accept="video/*" className="absolute inset-0 cursor-pointer opacity-0" onChange={event => updateCaptureArea(captureArea.id, { videoName: event.target.files?.[0]?.name || '' })} />
                        </label>
                      </div>
                    ))}
                  </div>
                </div>

                <div className="grid grid-cols-1 items-center gap-6 md:grid-cols-5">
                  <div className="md:col-span-3">
                    <p className="mb-2 font-bold text-gray-950">2. Upload the continuous connection route</p>
                    <UploadDropzone 
                      label="Upload halls, doors, landings & stairs video"
                      subLabel="Start in the first room and keep recording until every declared area and floor is connected."
                      acceptTypes="video/*"
                      iconType="video"
                      onUploadSimulated={(name) => setUploadedVideoName(name)}
                    />
                  </div>

                  <div className="md:col-span-2 bg-gray-50 p-4 rounded-xl border border-gray-100 space-y-2">
                    <p className="font-semibold text-gray-950 uppercase text-[10px]">Publication gate</p>
                    <div className="space-y-1.5 text-[10px] text-gray-600">
                      <div className="flex items-center gap-1.5"><Check className="h-3 w-3 text-emerald-600" /> Every declared area has its own scan</div>
                      <div className="flex items-center gap-1.5"><Check className="h-3 w-3 text-emerald-600" /> Three loops and 2+ minutes per room</div>
                      <div className="flex items-center gap-1.5"><Check className="h-3 w-3 text-emerald-600" /> Doors and stairs form one route</div>
                      <div className="flex items-center gap-1.5"><Check className="h-3 w-3 text-emerald-600" /> Each room is recognizable in review</div>
                      <div className="flex items-center gap-1.5"><Check className="h-3 w-3 text-emerald-600" /> Browser navigation passes before publish</div>
                    </div>
                  </div>
                </div>
              </div>
            )}

            {/* STEP 6: VERIFICATION DOCUMENTS */}
            {wizardStep === 6 && (
              <div className="space-y-4 text-xs">
                <div className="bg-teal-50 border border-teal-200 text-teal-900 p-4 rounded-xl space-y-1">
                  <p className="font-bold">Sri Lanka Land Registry (Sinnakkara ඔප්පුව) check</p>
                  <p className="text-gray-650 leading-relaxed font-sans">
                    Uploading identification and certified title draft checks protects you from fake broker dual-listings and establishes premium trust scores. Documents remain strictly confidential.
                  </p>
                </div>

                <div className="grid grid-cols-2 gap-4">
                  <div className="p-4 border rounded-xl space-y-2 text-center bg-gray-50">
                    <span className="font-semibold block">Owner NIC card / Passport</span>
                    <button
                      type="button"
                      onClick={() => setNicUploaded(prev => !prev)}
                      className={`text-[10px] py-1 px-3 rounded-md font-bold transition-all ${
                        nicUploaded ? 'bg-teal-600 text-white' : 'bg-white border border-gray-250 text-gray-700'
                      }`}
                    >
                      {nicUploaded ? 'NIC Uploaded' : 'Simulate NIC Upload'}
                    </button>
                  </div>

                  <div className="p-4 border rounded-xl space-y-2 text-center bg-gray-50">
                    <span className="font-semibold block">Property Deed draft (ඔප්පුව)</span>
                    <button
                      type="button"
                      onClick={() => setDeedUploaded(prev => !prev)}
                      className={`text-[10px] py-1 px-3 rounded-md font-bold transition-all ${
                        deedUploaded ? 'bg-teal-600 text-white' : 'bg-white border border-gray-250 text-gray-700'
                      }`}
                    >
                      {deedUploaded ? 'Deed Uploaded' : 'Simulate Deed Upload'}
                    </button>
                  </div>

                  <div className="p-4 border rounded-xl space-y-2 text-center bg-gray-50">
                    <span className="font-semibold block">Survey Blueprint plan * (පිඹුර)</span>
                    <button
                      type="button"
                      onClick={() => setSurveyUploaded(prev => !prev)}
                      className={`text-[10px] py-1 px-3 rounded-md font-bold transition-all ${
                        surveyUploaded ? 'bg-teal-600 text-white' : 'bg-white border border-gray-250 text-gray-700'
                      }`}
                    >
                      {surveyUploaded ? 'Survey Uploaded' : 'Simulate Survey Upload'}
                    </button>
                  </div>

                  <div className="p-4 border rounded-xl space-y-2 text-center bg-gray-50">
                    <span className="font-semibold block">Current Utility Bill invoice draft</span>
                    <button
                      type="button"
                      onClick={() => setUtilityUploaded(prev => !prev)}
                      className={`text-[10px] py-1 px-3 rounded-md font-bold transition-all ${
                        utilityUploaded ? 'bg-teal-600 text-white' : 'bg-white border border-gray-250 text-gray-700'
                      }`}
                    >
                      {utilityUploaded ? 'Utility Uploaded' : 'Simulate Utility Upload'}
                    </button>
                  </div>
                </div>
              </div>
            )}

            {/* STEP 7: REVIEW */}
            {wizardStep === 7 && (
              <div className="space-y-4 text-xs">
                <div className="bg-gray-50 p-5 rounded-2xl border space-y-3">
                  <h4 className="font-bold text-gray-900 border-b pb-2">Draft Specification Preview</h4>
                  <div className="grid grid-cols-2 gap-4">
                    <div>
                      <p className="text-gray-400">Heading:</p>
                      <p className="font-bold text-gray-800">{title || 'Eco Masterpiece Malabe'}</p>
                    </div>
                    <div>
                      <p className="text-gray-400">Property Category:</p>
                      <p className="font-bold text-gray-800">{type} (For {saleOrRent})</p>
                    </div>
                    <div>
                      <p className="text-gray-400">Target Price:</p>
                      <p className="font-bold text-teal-700">{formatLKR(Number(price))}</p>
                    </div>
                    <div>
                      <p className="text-gray-400">Approximate Location:</p>
                      <p className="font-bold text-gray-800">{city}, {district} District, {province} Province</p>
                    </div>
                    <div>
                      <p className="text-gray-400">Smart Video File:</p>
                      <p className="font-bold text-indigo-700">{uploadedVideoName || 'None uploaded'}</p>
                    </div>
                    <div>
                      <p className="text-gray-400">Identification Checked Status:</p>
                      <p className="font-bold text-emerald-700">{nicUploaded && deedUploaded ? 'Fully Verified' : 'Partially Uploaded'}</p>
                    </div>
                  </div>
                </div>
              </div>
            )}

            {/* Navigation footer of wizard */}
            <div className="flex justify-between pt-4 border-t border-gray-100">
              <button
                disabled={wizardStep === 1}
                onClick={() => setWizardStep(prev => prev - 1)}
                className="px-4 py-2 bg-gray-50 hover:bg-gray-150 disabled:opacity-40 disabled:cursor-not-allowed font-semibold text-xs rounded-xl border"
              >
                Previous Step
              </button>

              {wizardStep === 7 ? (
                <button
                  onClick={handleSubmitListing}
                  className="px-5 py-2.5 bg-teal-650 hover:bg-teal-700 text-white font-bold text-xs rounded-xl flex items-center gap-1 shadow-xs"
                >
                  <Plus className="h-4 w-4" /> Save Property For Audit Review
                </button>
              ) : (
                <button
                  onClick={() => setWizardStep(prev => prev + 1)}
                  className="px-5 py-2 bg-gray-900 hover:bg-gray-850 text-white font-semibold text-xs rounded-xl flex items-center gap-1 cursor-pointer"
                >
                  <span>Continue Step</span>
                  <ArrowRight className="h-4 w-4" />
                </button>
              )}
            </div>
          </div>
        )}

        {/* 4. AI TOUR JOBS TAB */}
        {!checkoutSimulated && activeTab === 'tours' && (
          <div className="space-y-6">
            <h3 className="font-semibold text-gray-900 text-sm border-b pb-2">Your 3D Reconstruction jobs</h3>

            {ownerTourJobs.length === 0 ? (
              <EmptyState 
                title="No 3D Reconstructions Active"
                desc="You can upload a continuous smartphone walk video in Create Listing Wizard, pay the flat 14.5k LKR service fee, and watch the photorealistic mesh render!"
                buttonLabel="List New Property"
                onAction={() => {
                  setActiveTab('create');
                  setWizardStep(1);
                }}
              />
            ) : (
              <div className="space-y-6">
                {ownerTourJobs.map(job => (
                  <div key={job.id} className="border border-gray-100 rounded-2xl p-5 space-y-4 shadow-3xs">
                    <div className="flex flex-wrap justify-between items-start gap-2 border-b border-gray-50 pb-3">
                      <div>
                        <span className="text-[9px] font-mono font-bold text-gray-400">Job Target ID: {job.id}</span>
                        <h4 className="font-bold text-xs sm:text-sm text-gray-900 leading-snug">{job.propertyTitle}</h4>
                      </div>

                      <div className="text-right">
                        <span className={`px-2 py-0.5 rounded text-[10px] font-semibold uppercase ${
                          job.status === 'Published' ? 'bg-teal-50 text-teal-800' :
                          job.status === 'Failed' ? 'bg-rose-50 text-rose-800' : 'bg-gray-50 text-gray-650 animate-pulse'
                        }`}>
                          {job.status}
                        </span>
                      </div>
                    </div>

                    <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
                      <div className="md:col-span-2 space-y-2 text-xs">
                        {job.status === 'Failed' ? (
                          <div className="bg-rose-50 border border-rose-250 text-rose-800 p-4 rounded-xl space-y-2">
                            <p className="font-bold flex items-center gap-1"><AlertTriangle className="h-4 w-4" /> Reconstruction failed - video quality error</p>
                            <p className="text-[10px] text-rose-800 font-sans leading-relaxed">
                              ERROR DETAIL: "{job.errorMessage}"
                            </p>
                            <p className="text-[10px] text-rose-850 bg-white/70 p-2 rounded leading-relaxed">
                              <strong>Retake advice:</strong> Use 0.5×, record three slow loops in every room, keep recording through doors and stairs, turn on all lights, and remove moving people or pets. WalkEstate doesn't charge for retaken videos!
                            </p>
                            <button
                              onClick={() => {
                                onUpdateTourJob(job.id, 'Video Uploaded', 10);
                                setTimeout(() => {
                                  onUpdateTourJob(job.id, 'Quality Checking', 25);
                                }, 5000);
                                setTimeout(() => {
                                  onUpdateTourJob(job.id, 'Creating 3D Model', 55);
                                }, 10000);
                                setTimeout(() => {
                                  onUpdateTourJob(job.id, 'Published', 100);
                                }, 20000);
                              }}
                              className="bg-rose-600 hover:bg-rose-700 text-white text-[10px] px-3 py-1.5 rounded-lg font-bold"
                            >
                              Simulate Action: Re-upload Verified Video
                            </button>
                          </div>
                        ) : job.status === 'Payment Required' ? (
                          <div className="bg-amber-50 border border-amber-200 text-amber-900 p-4 rounded-xl space-y-3 leading-relaxed">
                            <p className="font-bold">Awaiting Service Payment</p>
                            <p className="text-[11px] text-amber-700 font-sans">
                              Your video check score was {job.videoQualityScore || 80}/100. Excellent lighting! Proceed with checkout so we can queue the cloud rendering servers.
                            </p>
                            <button
                              onClick={() => handleTriggerCheckout(job.id)}
                              className="px-4 py-2 bg-amber-600 hover:bg-amber-700 text-white text-[10px] font-bold rounded-lg shadow-sm"
                            >
                              Pay Rs. 14,500 & Start compile
                            </button>
                          </div>
                        ) : (
                          <div className="space-y-4">
                            <div className="space-y-1">
                              <div className="flex justify-between font-mono text-[10px] text-gray-500 font-bold">
                                <span>RECONSTRUCTION PROGRESS:</span>
                                <span>{job.progressPercentage}%</span>
                              </div>
                              <div className="w-full bg-gray-100 h-2 rounded-full overflow-hidden">
                                <div className="bg-teal-600 h-2 transition-all duration-500" style={{ width: `${job.progressPercentage}%` }}></div>
                              </div>
                            </div>

                            <ProcessingTimeline currentStatus={job.status} />
                          </div>
                        )}
                      </div>

                      <div className="bg-gray-50 p-4 rounded-xl border text-[11px] space-y-3 shrink-0 text-gray-700">
                        <p className="font-bold border-b pb-1.5 uppercase text-[10px] tracking-wide">Job Info</p>
                        <p>Provider: <strong className="font-mono">{job.provider}</strong></p>
                        <p>Video checked score: <strong>{job.videoQualityScore ? `${job.videoQualityScore}/100` : 'Not evaluated yet'}</strong></p>
                        <p>Payment Invoice: <strong className={job.paymentStatus === 'Paid' ? 'text-teal-600' : 'text-amber-600'}>{job.paymentStatus}</strong></p>
                        <p>Registered at: <strong className="font-mono text-gray-600">{job.createdAt}</strong></p>
                      </div>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* 5. LEADS TAB */}
        {!checkoutSimulated && activeTab === 'leads' && (
          <div className="space-y-4">
            <h3 className="font-semibold text-gray-900 text-sm border-b pb-2">Direct Buyer Messages</h3>
            {ownerLeads.length === 0 ? (
              <EmptyState 
                title="No buyer inquiries yet"
                desc="When buyers navigate virtually room-by-room in your property, their contact triggers automatically load here and dial your WhatsApp inbox!"
              />
            ) : (
              <div className="space-y-4">
                {ownerLeads.map(lead => (
                  <LeadCard 
                    key={lead.id} 
                    lead={lead} 
                    onStatusChange={onUpdateLeadStatus}
                    onSaveNotes={onSaveLeadNotes}
                  />
                ))}
              </div>
            )}
          </div>
        )}

        {/* 6. PAYMENTS TAB */}
        {!checkoutSimulated && activeTab === 'payments' && (
          <div className="space-y-4">
            <h3 className="font-semibold text-gray-900 text-sm border-b pb-2">Billing Receipts ledger</h3>
            
            {ownerPayments.length === 0 ? (
              <EmptyState 
                title="No historical invoices found"
                desc="Invoices and receipts for verification and 3D modeling jobs appear here once compiled."
              />
            ) : (
              <div className="space-y-3 font-sans text-xs">
                {ownerPayments.map(pay => (
                  <div key={pay.id} className="border border-gray-100 rounded-xl p-4 flex justify-between items-center bg-gray-50/50">
                    <div className="space-y-1">
                      <span className="text-[10px] font-mono text-gray-400">Order Ref: {pay.id} • {pay.date}</span>
                      <p className="font-bold text-gray-900">{pay.purpose}</p>
                      <p className="text-[11px] text-gray-500">Gateway: {pay.provider} sandbox LKR Channel</p>
                    </div>

                    <div className="text-right space-y-1">
                      <span className="font-bold text-teal-700 font-mono text-sm">{formatLKR(pay.amountLKR)}</span>
                      <p className="text-[10px] text-emerald-800 font-bold flex items-center gap-0.5 justify-end">
                        <CheckCircle className="h-3.5 w-3.5 text-emerald-600" /> {pay.status}
                      </p>
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
        )}

        {/* 7. VERIFICATION CHECK */}
        {!checkoutSimulated && activeTab === 'verification' && (
          <div className="space-y-6">
            <h3 className="font-semibold text-gray-900 text-sm border-b pb-2">Identify and Deeds Check status</h3>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
              <div className="md:col-span-2 space-y-4">
                <VerificationStatusCard 
                  listing={ownerListings[0] || listings[0]} 
                  onTriggerSelfVerification={() => {
                    setNicUploaded(true);
                    setDeedUploaded(true);
                    setSurveyUploaded(true);
                    setUtilityUploaded(true);
                    alert('Simulated Upload: Standard documents submitted! Click step review inside create tab or refresh metrics.');
                  }}
                />

                <div className="p-4 bg-gray-50 rounded-xl border text-xs text-gray-650 leading-relaxed font-sans">
                  <strong>Verification guidelines for Sri Lankan Property Owners:</strong>
                  <ul className="list-disc pl-4 space-y-1 mt-2">
                    <li>Certified deed draft page images must prominently show the land register folio allocation codes.</li>
                    <li>NIC photo details are checked for address name mapping to prevent broker duplicate accounts.</li>
                    <li>Attorney certifications can be requested by emailing verified certificates to desk@walkestate.lk.</li>
                  </ul>
                </div>
              </div>

              <div className="bg-teal-950 text-teal-50 p-5 rounded-2xl border border-teal-900 h-fit space-y-3">
                <h4 className="font-bold text-sm text-teal-300">Why are direct deeds verified?</h4>
                <p className="text-[11px] leading-relaxed text-teal-100/70 font-sans">
                  Dual-posted broker placeholders represent over 60% of classical property websites in Sri Lanka, creating confusion about target units, pricing inflation, and legal safety of land titles. WalkEstate guarantees direct checked properties only.
                </p>
              </div>
            </div>
          </div>
        )}

        {/* 8. SETTINGS TAB */}
        {!checkoutSimulated && activeTab === 'settings' && (
          <div className="space-y-4 text-xs font-sans text-gray-700">
            <h3 className="font-semibold text-gray-900 text-sm border-b pb-2">Owner Profile Settings</h3>
            <div className="space-y-3 max-w-md">
              <div className="space-y-1">
                <label className="font-bold text-gray-600">Registered Name</label>
                <input type="text" className="w-full p-2 border bg-gray-50 rounded" value="Mr. Rohan de Silva" readOnly />
              </div>

              <div className="space-y-1">
                <label className="font-bold text-gray-600">Verified WhatsApp Phone</label>
                <input type="text" className="w-full p-2 border bg-gray-50 rounded font-mono" value="+94 77 123 4567" readOnly />
              </div>

              <div className="space-y-1">
                <label className="font-bold text-gray-600">Contact Email</label>
                <input type="text" className="w-full p-2 border bg-gray-50 rounded font-mono" value="rohandesilva@gmail.com" readOnly />
              </div>

              <div className="bg-teal-50 text-teal-800 p-3 rounded-lg text-xs">
                To edit registered cell contacts and pass owner verification protocols, kindly message the support line info@walkestate.lk with updated deed folios.
              </div>
            </div>
          </div>
        )}
      </main>
    </div>
  );
};
