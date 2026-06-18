import { PropertyListing, TourJob, Lead, PlatformPayment } from '../types';

export const mockListings: PropertyListing[] = [
  {
    id: 'prop-1',
    title: 'Modern 4-Bedroom Eco-Architect House',
    description: 'This uniquely designed split-level, architectural masterpiece is situated in a highly residential, serene neighborhood in Thalahena, Malabe. Boasting high ceilings, custom brickwork, open courtyards, solar panels, and custom-designed teak fittings. The property represents contemporary Sri Lankan architectural excellence at its finest.',
    priceLKR: 65000000, // 65 Million LKR
    type: 'House',
    saleOrRent: 'Sale',
    location: {
      province: 'Western',
      district: 'Colombo',
      city: 'Malabe',
      area: 'Thalahena',
      exactAddress: '42/12, Orchid Lane, Thalahena, Malabe',
      isPublicAddress: false
    },
    bedrooms: 4,
    bathrooms: 4,
    floorAreaSqFt: 3200,
    landSizePerches: 10.5,
    parkingSpaces: 2,
    floorsCount: 3,
    furnishedStatus: 'Semi-Furnished',
    features: ['Solar Power System', 'CCTV Security', 'Rooftop Lounge', 'Indoor Courtyard', 'Hot Water', 'Maid Room'],
    images: [
      'https://images.unsplash.com/photo-1512917774080-9991f1c4c750?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1600585154340-be6161a56a0c?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1600607687939-ce8a6c25118c?auto=format&fit=crop&w=1200&q=80'
    ],
    videoUrl: 'https://assets.mixkit.co/videos/preview/mixkit-modern-apartment-with-clean-interior-41662-large.mp4',
    walkTourEnabled: true,
    walkTourUrl: 'prop-1-tour',
    verifiedOwner: true,
    trustScore: 95,
    documents: {
      nicUploaded: true,
      deedUploaded: true,
      surveyPlanUploaded: true,
      utilityBillUploaded: true
    },
    status: 'Live',
    ownerId: 'owner-101',
    ownerName: 'Mr. Rohan de Silva',
    ownerPhone: '+94 77 123 4567',
    ownerEmail: 'rohandesilva@gmail.com',
    lawyerReviewed: true
  },
  {
    id: 'prop-2',
    title: 'Luxury 3-Bedroom Sky Apartment',
    description: 'A sophisticated luxury apartment inside Prime Residencies, Kottawa. Extremely accessible, located just 3 minutes away from the Highway entrance. Offering a fully equipped gym, infinity pool, 24/7 high-fidelity security, standby generator, smart lighting system, and breathtaking sunset views over the wet lands.',
    priceLKR: 38000000, // 38 Million LKR
    type: 'Apartment',
    saleOrRent: 'Sale',
    location: {
      province: 'Western',
      district: 'Colombo',
      city: 'Kottawa',
      area: 'Highway Access Zone',
      exactAddress: 'Tower B, Flat 8F, Prime Residencies, Kottawa',
      isPublicAddress: false
    },
    bedrooms: 3,
    bathrooms: 2,
    floorAreaSqFt: 1450,
    landSizePerches: 0,
    parkingSpaces: 1,
    floorsCount: 1,
    furnishedStatus: 'Furnished',
    features: ['Swimming Pool', 'Gymnasium', 'Fiber Broadband', 'Central Gas', 'Elevator', 'Backup Generator'],
    images: [
      'https://images.unsplash.com/photo-1545324418-cc1a3fa10c00?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1502672260266-1c1ef2d93688?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1560448204-e02f11c3d0e2?auto=format&fit=crop&w=1200&q=80'
    ],
    videoUrl: 'https://assets.mixkit.co/videos/preview/mixkit-walking-through-a-bright-modern-living-room-41660-large.mp4',
    walkTourEnabled: true,
    walkTourUrl: 'prop-2-tour',
    verifiedOwner: true,
    trustScore: 85,
    documents: {
      nicUploaded: true,
      deedUploaded: true,
      surveyPlanUploaded: false,
      utilityBillUploaded: true
    },
    status: 'Live',
    ownerId: 'owner-102',
    ownerName: 'Mrs. Sanduni Perera',
    ownerPhone: '+94 76 987 6543',
    ownerEmail: 'sanduni.perera90@outlook.com',
    lawyerReviewed: false
  },
  {
    id: 'prop-3',
    title: 'Serene Residential Land Plot near Lake',
    description: 'A beautiful rectangular bare land plot on Malabe Road, Maharagama. Fronting a peaceful public reservation lake walk. Excellent hard-soil land ideal for immediate residential development. Peaceful and secured neighborhood with tap water and three-phase electricity already supplied.',
    priceLKR: 18500000, // 18.5 Million LKR
    type: 'Land',
    saleOrRent: 'Sale',
    location: {
      province: 'Western',
      district: 'Colombo',
      city: 'Maharagama',
      area: 'Lake Walkway',
      exactAddress: 'Lot 15, Lake View Road, Maharagama',
      isPublicAddress: true
    },
    landSizePerches: 12.0,
    furnishedStatus: 'Unfurnished',
    features: ['Water Connection', 'Three-Phase Power', 'Cleared Boundary Walls', '20ft Access Road'],
    images: [
      'https://images.unsplash.com/photo-1500382017468-9049fed747ef?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1500530855697-b586d89ba3ee?auto=format&fit=crop&w=1200&q=80'
    ],
    walkTourEnabled: false,
    verifiedOwner: true,
    trustScore: 75,
    documents: {
      nicUploaded: true,
      deedUploaded: true,
      surveyPlanUploaded: true,
      utilityBillUploaded: false
    },
    status: 'Live',
    ownerId: 'owner-103',
    ownerName: 'Dr. Nadeesha Fernando',
    ownerPhone: '+94 71 444 5555',
    ownerEmail: 'nadeesha.fernando@mrt.ac.lk',
    lawyerReviewed: true
  },
  {
    id: 'prop-4',
    title: 'Premium Corporate Hub Office Complex',
    description: 'A 5-story commercial property located in Nugegoda junction with maximum road frontage. Equipped with sub-sectioned air conditioning, a passenger lift, safe underground fire suppression, separate female/male washrooms on each floor, and parking space for up to 6 vehicles. Unrivaled signage value for Sri Lankan top-tier corporate tenants.',
    priceLKR: 145000000, // 145 Million LKR
    type: 'Commercial',
    saleOrRent: 'Sale',
    location: {
      province: 'Western',
      district: 'Colombo',
      city: 'Nugegoda',
      area: 'High Level Road Frontage',
      exactAddress: '430, High Level Road, Nugegoda',
      isPublicAddress: false
    },
    floorAreaSqFt: 5500,
    landSizePerches: 15.0,
    parkingSpaces: 6,
    floorsCount: 5,
    furnishedStatus: 'Unfurnished',
    features: ['Elevator', 'Fitted central AC', 'Fire Safety Alarm', 'Basement Parking', 'Highway proximity'],
    images: [
      'https://images.unsplash.com/photo-1486406146926-c627a92ad1ab?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1497366216548-37526070297c?auto=format&fit=crop&w=1200&q=80'
    ],
    videoUrl: 'https://assets.mixkit.co/videos/preview/mixkit-modern-office-hall-with-big-glass-windows-41661-large.mp4',
    walkTourEnabled: true,
    walkTourUrl: 'prop-4-tour',
    verifiedOwner: true,
    trustScore: 100,
    documents: {
      nicUploaded: true,
      deedUploaded: true,
      surveyPlanUploaded: true,
      utilityBillUploaded: true
    },
    status: 'Live',
    ownerId: 'owner-104',
    ownerName: 'Apex Investments PLC',
    ownerPhone: '+94 11 234 5678',
    ownerEmail: 'realestate@apex.lk',
    lawyerReviewed: true
  },
  {
    id: 'prop-5',
    title: 'Dutch Garden Villa Galle Fort',
    description: 'A carefully restored historic Dutch Colonial styled boutique villa inside the Galle Fort UNESCO World Heritage site. Extremely high demand for premium tourist bookings. Featuring absolute privacy, a lush internal courtyard, timber pillars, high wooden roofs, antique colonial items, and direct access to major tourist streets.',
    priceLKR: 110000000, 
    type: 'House',
    saleOrRent: 'Sale',
    location: {
      province: 'Southern',
      district: 'Galle',
      city: 'Galle',
      area: 'Fort Central',
      exactAddress: '12, Church Street, Galle Fort, Galle',
      isPublicAddress: false
    },
    bedrooms: 3,
    bathrooms: 3,
    floorAreaSqFt: 2200,
    landSizePerches: 8.5,
    parkingSpaces: 1,
    floorsCount: 2,
    furnishedStatus: 'Furnished',
    features: ['Internal Courtyard', 'Fully Air Conditioned', 'Antiques Included', 'Heritage Cert', 'Tourist Approved'],
    images: [
      'https://images.unsplash.com/photo-1540555700478-4be289fbecef?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1564013799919-ab600027ffc6?auto=format&fit=crop&w=1200&q=80'
    ],
    videoUrl: 'https://assets.mixkit.co/videos/preview/mixkit-luxury-villa-and-outdoor-living-area-41659-large.mp4',
    walkTourEnabled: true,
    walkTourUrl: 'prop-5-tour',
    verifiedOwner: false,
    trustScore: 45,
    documents: {
      nicUploaded: true,
      deedUploaded: false,
      surveyPlanUploaded: false,
      utilityBillUploaded: false
    },
    status: 'Live',
    ownerId: 'owner-105',
    ownerName: 'Mr. Kumar Sangakkara',
    ownerPhone: '+94 77 999 8888',
    ownerEmail: 'kugale199@gallefort.com',
    lawyerReviewed: false
  },
  {
    id: 'prop-6',
    title: 'Brand New Contemporary House Kandy',
    description: 'Beautiful 4-bedroom panoramic estate located in Primrose Gardens, Kandy. It offers dynamic mountain range visual outlines, cold breeze, and organic stone layouts. Complete with high class standard construction material, custom premium jackwood doors, modern granite-laden kitchen, and safe surroundings.',
    priceLKR: 49000000,
    type: 'House',
    saleOrRent: 'Sale',
    location: {
      province: 'Central',
      district: 'Kandy',
      city: 'Kandy',
      area: 'Primrose Gardens',
      exactAddress: '88, Hill Crest Road, Primrose Gardens, Kandy',
      isPublicAddress: false
    },
    bedrooms: 4,
    bathrooms: 3,
    floorAreaSqFt: 2800,
    landSizePerches: 15.0,
    parkingSpaces: 2,
    floorsCount: 2,
    furnishedStatus: 'Unfurnished',
    features: ['Mountain Views', 'Granite Kitchen', 'Double Garage', 'Heated Showers', 'Balcony Hub'],
    images: [
      'https://images.unsplash.com/photo-1613490493576-7fde63acd811?auto=format&fit=crop&w=1200&q=80',
      'https://images.unsplash.com/photo-1613977257363-707ba9348227?auto=format&fit=crop&w=1200&q=80'
    ],
    videoUrl: 'https://assets.mixkit.co/videos/preview/mixkit-modern-kitchen-and-dining-room-41663-large.mp4',
    walkTourEnabled: true,
    walkTourUrl: 'prop-6-tour',
    verifiedOwner: true,
    trustScore: 90,
    documents: {
      nicUploaded: true,
      deedUploaded: true,
      surveyPlanUploaded: true,
      utilityBillUploaded: true
    },
    status: 'Live',
    ownerId: 'owner-106',
    ownerName: 'Mr. Amal Alwis',
    ownerPhone: '+94 72 222 3333',
    ownerEmail: 'amal.alwis.kandy@outlook.com',
    lawyerReviewed: true
  }
];

export const mockTourJobs: TourJob[] = [
  {
    id: 'job-101',
    propertyId: 'prop-1',
    propertyTitle: 'Modern 4-Bedroom Eco-Architect House',
    ownerId: 'owner-101',
    ownerName: 'Mr. Rohan de Silva',
    status: 'Published',
    progressPercentage: 100,
    videoQualityScore: 92,
    provider: 'WalkEstate AI Eng v1.2',
    paymentStatus: 'Paid',
    createdAt: '2026-06-15 14:32'
  },
  {
    id: 'job-102',
    propertyId: 'prop-2',
    propertyTitle: 'Luxury 3-Bedroom Sky Apartment',
    ownerId: 'owner-102',
    ownerName: 'Mrs. Sanduni Perera',
    status: 'Published',
    progressPercentage: 100,
    videoQualityScore: 88,
    provider: 'Gaussian Reconstruction Engine',
    paymentStatus: 'Paid',
    createdAt: '2026-06-16 10:15'
  },
  {
    id: 'job-103',
    propertyId: 'prop-6',
    propertyTitle: 'Brand New Contemporary House Kandy',
    ownerId: 'owner-106',
    ownerName: 'Mr. Amal Alwis',
    status: 'Creating 3D Model',
    progressPercentage: 65,
    videoQualityScore: 84,
    provider: 'WalkEstate AI Eng v1.2',
    paymentStatus: 'Paid',
    createdAt: '2026-06-17 08:30'
  },
  {
    id: 'job-104',
    propertyId: 'prop-5',
    propertyTitle: 'Dutch Garden Villa Galle Fort',
    ownerId: 'owner-105',
    ownerName: 'Mr. Kumar Sangakkara',
    status: 'Payment Required',
    progressPercentage: 20,
    videoQualityScore: 78,
    provider: 'IndoorPhotogrammetry v2',
    paymentStatus: 'Unpaid',
    createdAt: '2026-06-17 09:12'
  },
  {
    id: 'job-105',
    propertyId: 'prop-new',
    propertyTitle: 'Negombo Beach View Penthouse',
    ownerId: 'owner-new',
    ownerName: 'Ms. Dilani de Alwis',
    status: 'Failed',
    progressPercentage: 15,
    videoQualityScore: 32,
    provider: 'WalkEstate AI Eng v1.2',
    paymentStatus: 'Paid',
    errorMessage: 'Camera shake too high. Average motion vectors exceed safe reconstruction limits. Video too dark in Kitchen segment.',
    createdAt: '2026-06-16 17:45'
  }
];

export const mockLeads: Lead[] = [
  {
    id: 'lead-1',
    buyerName: 'Asela Gunawardhana',
    buyerPhone: '0773344556',
    buyerEmail: 'asela.gunawardhana@gmail.com',
    message: 'Hello, I loved the AI walkthrough! The upstairs veranda and brick work look excellent. I would like to schedule a physical visit to the Thalahena property on Saturday evening.',
    propertyId: 'prop-1',
    propertyTitle: 'Modern 4-Bedroom Eco-Architect House',
    status: 'New',
    whatsappClicked: true,
    callClicked: false,
    date: '2026-06-17 08:42',
    notes: 'Requested visit time: After 4 PM on Saturday. Appears highly motivated.'
  },
  {
    id: 'lead-2',
    buyerName: 'Fathima Rizna',
    buyerPhone: '0761122334',
    buyerEmail: 'rizna.fathima@outlook.com',
    message: 'Is the apartment in Kottawa fully furnished as shown in the virtual room tour? Also, let me know if the price of 38 Million LKR can be slightly negotiated for a prompt cash settlement.',
    propertyId: 'prop-2',
    propertyTitle: 'Luxury 3-Bedroom Sky Apartment',
    status: 'Contacted',
    whatsappClicked: false,
    callClicked: true,
    date: '2026-06-16 15:20',
    notes: 'Already sent the custom inventory list of furniture via WhatsApp, waiting for client response.'
  },
  {
    id: 'lead-3',
    buyerName: 'Ranjith Wijesinghe',
    buyerPhone: '0715566778',
    buyerEmail: 'ranjith_w@wijesinghe-assoc.lk',
    message: 'Dear Apex Investments property team, we are a software firm with 40 people. We reviewed the entire walking tour of your Nugegoda office. Can you confirm the lift loading capacity and if we can lease for a starting contract of 3 years minimum?',
    propertyId: 'prop-4',
    propertyTitle: 'Premium Corporate Hub Office Complex',
    status: 'Visit Scheduled',
    whatsappClicked: true,
    callClicked: true,
    date: '2026-06-15 11:10',
    notes: 'Meeting scheduled at Nugegoda premises on Monday at 10:00 AM with their corporate lawyer and COO.'
  }
];

export const mockPayments: PlatformPayment[] = [
  {
    id: 'pay-201',
    listingId: 'prop-1',
    listingTitle: 'Modern 4-Bedroom Eco-Architect House',
    ownerId: 'owner-101',
    ownerName: 'Mr. Rohan de Silva',
    purpose: 'AI Tour Generation',
    amountLKR: 14500,
    provider: 'PayHere',
    status: 'Completed',
    date: '2026-06-15 12:12'
  },
  {
    id: 'pay-202',
    listingId: 'prop-1',
    listingTitle: 'Modern 4-Bedroom Eco-Architect House',
    ownerId: 'owner-101',
    ownerName: 'Mr. Rohan de Silva',
    purpose: 'Verified Listing Badge',
    amountLKR: 4900,
    provider: 'WEBXPAY',
    status: 'Completed',
    date: '2026-06-15 12:20'
  },
  {
    id: 'pay-203',
    listingId: 'prop-2',
    listingTitle: 'Luxury 3-Bedroom Sky Apartment',
    ownerId: 'owner-102',
    ownerName: 'Mrs. Sanduni Perera',
    purpose: 'AI Tour Generation',
    amountLKR: 14500,
    provider: 'PayHere',
    status: 'Completed',
    date: '2026-06-16 09:30'
  }
];

export const SriLankaLocations = {
  provinces: ['Western', 'Central', 'Southern', 'North Western', 'Sabaragamuwa', 'Uva', 'Eastern', 'North Central', 'Northern'],
  districtsByProvince: {
    'Western': ['Colombo', 'Gampaha', 'Kalutara'],
    'Central': ['Kandy', 'Matale', 'Nuwara Eliya'],
    'Southern': ['Galle', 'Matara', 'Hambantota'],
    'North Western': ['Kurunegala', 'Puttalam'],
    'Sabaragamuwa': ['Ratnapura', 'Kegalle'],
    'Uva': ['Badulla', 'Monaragala'],
    'Eastern': ['Trincomalee', 'Batticaloa', 'Ampara'],
    'North Central': ['Anuradhapura', 'Polonnaruwa'],
    'Northern': ['Jaffna', 'Kilinochchi', 'Mannar', 'Mullaitivu', 'Vavuniya']
  } as Record<string, string[]>,
  citiesByDistrict: {
    'Colombo': ['Malabe', 'Kottawa', 'Maharagama', 'Nugegoda', 'Colombo 03', 'Colombo 07', 'Battaramulla', 'Mount Lavinia', 'Moratuwa'],
    'Galle': ['Galle Fort', 'Hikkaduwa', 'Unawatuna', 'Ambalangoda'],
    'Kandy': ['Kandy', 'Peradeniya', 'Katugastota', 'Kundasale']
  } as Record<string, string[]>
};
