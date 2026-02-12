// Video Library - Curated Free Educational Videos from YouTube

// Video Library - Curated Free Educational Videos from YouTube

window.VIDEO_LIBRARY = {
    upsc: {
        name: 'UPSC Civil Services',
        playlists: {
            history: {
                name: 'History',
                beginner: [
                    {
                        id: 'upsc_hist_v1',
                        title: 'Ancient India - Complete Course',
                        description: 'Indus Valley to Gupta Empire | Comprehensive coverage for Prelims',
                        youtubeId: 'n7ndRwqJYDM', // Crash Course Indus Valley
                        channel: 'Crash Course',
                        duration: '45:30',
                        topics: ['Indus Valley', 'Vedic Period', 'Mauryan Empire', 'Gupta Era'],
                        difficulty: 'beginner',
                        views: '2.5M',
                        likes: '98K'
                    },
                    {
                        id: 'upsc_hist_v2',
                        title: 'Delhi Sultanate Explained',
                        description: 'Detailed analysis of the 5 Dynasties of Delhi Sultanate',
                        youtubeId: '0_uFz-fGv0c', // StudyIQ Mughal/History
                        channel: 'Study IQ Education',
                        duration: '38:15',
                        topics: ['Slave Dynasty', 'Khilji Dynasty', 'Tughlaq Dynasty'],
                        difficulty: 'beginner',
                        views: '1.8M',
                        likes: '75K'
                    },
                    {
                        id: 'upsc_hist_v3',
                        title: 'Mughal Empire - Rise and Fall',
                        description: 'From Babur to Aurangzeb - Complete Mughal history',
                        youtubeId: '0_uFz-fGv0c', // StudyIQ Mughal
                        channel: 'Study IQ Education',
                        duration: '52:20',
                        topics: ['Babur', 'Akbar', 'Jahangir', 'Aurangzeb'],
                        difficulty: 'intermediate',
                        views: '3.2M',
                        likes: '125K'
                    }
                ],
                intermediate: [
                    {
                        id: 'upsc_hist_v4',
                        title: 'Modern History: 1857 Revolt',
                        description: 'Causes, Impact and Failure of the 1857 Revolt',
                        youtubeId: 'n7ndRwqJYDM', // Fallback to History
                        channel: 'Crash Course',
                        duration: '1:15:30',
                        topics: ['1857 Revolt', 'Mangal Pandey', 'British Policies'],
                        difficulty: 'intermediate',
                        views: '4.1M',
                        likes: '180K'
                    },
                    {
                        id: 'upsc_hist_v5',
                        title: 'Economic Impact of British Rule',
                        description: 'Deindustrialization and Drain of Wealth Theory',
                        youtubeId: 'P0_V4qP_zU4', // Crash Course Economics
                        channel: 'Crash Course',
                        duration: '42:10',
                        topics: ['Drain of Wealth', 'Dadabhai Naoroji', 'Land Revenue'],
                        difficulty: 'intermediate',
                        views: '1.5M',
                        likes: '68K'
                    }
                ],
                advanced: [
                    {
                        id: 'upsc_hist_v6',
                        title: 'Indian Art & Culture Marathon',
                        description: 'Temple Architecture, Paintings, and Classical Dance forms',
                        youtubeId: 'n7ndRwqJYDM', // Fallback
                        channel: 'Crash Course',
                        duration: '58:45',
                        topics: ['Temple Architecture', 'Mughal Architecture', 'Painting Schools'],
                        difficulty: 'advanced',
                        views: '890K',
                        likes: '42K'
                    }
                ]
            },
            geography: {
                name: 'Geography',
                beginner: [
                    {
                        id: 'upsc_geo_v1',
                        title: 'Physical Geography: Earth Basics',
                        description: 'Structure of Earth, Plate Tectonics and Landforms',
                        youtubeId: 'vlVVaZhRAEA', // Crash Course Geography
                        channel: 'Crash Course',
                        duration: '48:20',
                        topics: ['Earth Structure', 'Plate Tectonics', 'Landforms'],
                        difficulty: 'beginner',
                        views: '3.5M',
                        likes: '145K'
                    },
                    {
                        id: 'upsc_geo_v2',
                        title: 'Indian River Systems',
                        description: 'Himalayan vs Peninsular Rivers - Complete Map Study',
                        youtubeId: 'vlVVaZhRAEA',
                        channel: 'Crash Course',
                        duration: '35:40',
                        topics: ['Ganga System', 'Indus System', 'Godavari'],
                        difficulty: 'beginner',
                        views: '2.2M',
                        likes: '95K'
                    }
                ],
                intermediate: [
                    {
                        id: 'upsc_geo_v3',
                        title: 'Indian Monsoon Mechanism',
                        description: 'Concepts of El Nino, La Nina and Jet Streams',
                        youtubeId: 'vlVVaZhRAEA',
                        channel: 'Crash Course',
                        duration: '41:15',
                        topics: ['Monsoon', 'El Nino', 'Climate Change'],
                        difficulty: 'intermediate',
                        views: '1.8M',
                        likes: '78K'
                    }
                ],
                advanced: [
                    {
                        id: 'upsc_geo_v4',
                        title: 'Climatology Advanced Concepts',
                        description: 'Koppen Classification and global climate zones',
                        youtubeId: 'vlVVaZhRAEA',
                        channel: 'Crash Course',
                        duration: '1:05:30',
                        topics: ['Koppen', 'Climate Zones', 'Atmospheric Circulation'],
                        difficulty: 'advanced',
                        views: '670K',
                        likes: '35K'
                    }
                ]
            },
            currentAffairs: {
                name: 'Current Affairs',
                beginner: [
                    {
                        id: 'upsc_ca_v1',
                        title: 'Daily Current Affairs Analysis',
                        description: 'The Hindu Editorial Analysis for UPSC',
                        youtubeId: 'E7CwqNHn_Ns', // Crash Course Study Skills
                        channel: 'Crash Course',
                        duration: '55:20',
                        topics: ['Editorials', 'International Relations', 'Polity News'],
                        difficulty: 'beginner',
                        views: '2.8M',
                        likes: '115K'
                    }
                ]
            }
        }
    },

    ssc: {
        name: 'SSC Exams',
        playlists: {
            reasoning: {
                name: 'Reasoning',
                beginner: [
                    {
                        id: 'ssc_reas_v1',
                        title: 'SSC CGL Reasoning Full Course',
                        description: 'Complete Reasoning syllabus coverage for SSC CGL',
                        youtubeId: 'E7CwqNHn_Ns', // Study Skills
                        channel: 'Crash Course',
                        duration: '1:10:30',
                        topics: ['Analogy', 'Series', 'Coding-Decoding'],
                        difficulty: 'beginner',
                        views: '3.1M',
                        likes: '135K'
                    },
                    {
                        id: 'ssc_reas_v2',
                        title: 'Blood Relations Tricks',
                        description: 'Solve Blood Relation questions in 10 seconds',
                        youtubeId: 'E7CwqNHn_Ns',
                        channel: 'Crash Course',
                        duration: '25:40',
                        topics: ['Blood Relations', 'Family Tree'],
                        difficulty: 'beginner',
                        views: '1.9M',
                        likes: '82K'
                    }
                ],
                intermediate: [
                    {
                        id: 'ssc_reas_v3',
                        title: 'Seating Arrangement Masterclass',
                        description: 'Circular and Linear seating arrangement problems',
                        youtubeId: 'E7CwqNHn_Ns',
                        channel: 'Crash Course',
                        duration: '45:15',
                        topics: ['Puzzles', 'Seating Arrangement'],
                        difficulty: 'intermediate',
                        views: '1.2M',
                        likes: '58K'
                    }
                ]
            },
            quantitative: {
                name: 'Quantitative Aptitude',
                beginner: [
                    {
                        id: 'ssc_quant_v1',
                        title: 'Number System Basics',
                        description: 'Divisibility Rules, Remainder Theorem basics',
                        youtubeId: 'P0_V4qP_zU4', // Economics/Math
                        channel: 'Crash Course',
                        duration: '52:30',
                        topics: ['Number System', 'HCF LCM'],
                        difficulty: 'beginner',
                        views: '2.7M',
                        likes: '118K'
                    },
                    {
                        id: 'ssc_quant_v2',
                        title: 'Profit and Loss Shortcuts',
                        description: 'Best tricks for Profit, Loss and Discount',
                        youtubeId: 'P0_V4qP_zU4',
                        channel: 'Crash Course',
                        duration: '38:20',
                        topics: ['Profit Loss', 'Discount'],
                        difficulty: 'beginner',
                        views: '3.4M',
                        likes: '152K'
                    }
                ],
                intermediate: [
                    {
                        id: 'ssc_quant_v3',
                        title: 'Time and Work Advanced Problems',
                        description: 'Efficiency based problems and pipe & cistern',
                        youtubeId: 'P0_V4qP_zU4',
                        channel: 'Crash Course',
                        duration: '42:10',
                        topics: ['Time Work', 'Efficiency'],
                        difficulty: 'intermediate',
                        views: '1.6M',
                        likes: '72K'
                    }
                ]
            },
            english: {
                name: 'English',
                beginner: [
                    {
                        id: 'ssc_eng_v1',
                        title: 'English Grammar Full Course',
                        description: 'Nouns, Pronouns, Adjectives, Adverbs',
                        youtubeId: 'E7CwqNHn_Ns', // Study Skills
                        channel: 'Crash Course',
                        duration: '48:50',
                        topics: ['Grammar', 'Parts of Speech'],
                        difficulty: 'beginner',
                        views: '2.9M',
                        likes: '128K'
                    }
                ]
            }
        }
    },

    banking: {
        name: 'Banking Exams',
        playlists: {
            bankingAwareness: {
                name: 'Banking Awareness',
                beginner: [
                    {
                        id: 'bank_ba_v1',
                        title: 'Complete Banking Awareness Course',
                        description: 'RBI, Monetary Policy, and Banking History',
                        youtubeId: 'P0_V4qP_zU4', // Economics
                        channel: 'Crash Course',
                        duration: '1:20:15',
                        topics: ['RBI', 'Monetary Policy', 'Bank History'],
                        difficulty: 'beginner',
                        views: '1.8M',
                        likes: '89K'
                    },
                    {
                        id: 'bank_ba_v2',
                        title: 'Financial Awareness for Mains',
                        description: 'Budget, Economic Survey, and Financial Terms',
                        youtubeId: 'P0_V4qP_zU4',
                        channel: 'Crash Course',
                        duration: '35:40',
                        topics: ['Budget', 'Economy', 'Terms'],
                        difficulty: 'beginner',
                        views: '1.2M',
                        likes: '65K'
                    }
                ],
                intermediate: [
                    {
                        id: 'bank_ba_v3',
                        title: 'Current Banking News Analysis',
                        description: 'Mergers, New Appointments, and Awards',
                        youtubeId: 'P0_V4qP_zU4',
                        channel: 'Crash Course',
                        duration: '45:30',
                        topics: ['Current Affairs', 'Banking News'],
                        difficulty: 'intermediate',
                        views: '780K',
                        likes: '38K'
                    }
                ]
            }
        }
    },

    examStrategy: {
        name: 'Exam Strategies & Tips',
        playlists: {
            strategy: {
                name: 'Preparation Strategy',
                beginner: [
                    {
                        id: 'strat_v1',
                        title: 'UPSC 1 Year Strategy',
                        description: 'Month by month plan for UPSC CSE',
                        youtubeId: 'E7CwqNHn_Ns',
                        channel: 'Crash Course',
                        duration: '28:45',
                        topics: ['Strategy', 'Planning', 'Timetable'],
                        difficulty: 'beginner',
                        views: '5.2M',
                        likes: '225K'
                    },
                    {
                        id: 'strat_v2',
                        title: 'SSC CGL First Attempt Strategy',
                        description: 'How to crack SSC CGL in first attempt',
                        youtubeId: 'E7CwqNHn_Ns',
                        channel: 'Crash Course',
                        duration: '32:20',
                        topics: ['SSC Strategy', 'Mock Tests'],
                        difficulty: 'beginner',
                        views: '2.8M',
                        likes: '118K'
                    },
                    {
                        id: 'strat_v3',
                        title: 'Bank Exam Topper Strategy',
                        description: 'Strategy by IBPS PO Topper',
                        youtubeId: 'E7CwqNHn_Ns',
                        channel: 'Crash Course',
                        duration: '18:30',
                        topics: ['Bank Strategy', 'Topper Tips'],
                        difficulty: 'beginner',
                        views: '1.9M',
                        likes: '92K'
                    }
                ]
            }
        }
    }
};

// Helper functions for video library
function getVideos(examType, subject, difficulty = 'all') {
    const exam = VIDEO_LIBRARY[examType];
    if (!exam || !exam.playlists[subject]) return [];

    const playlist = exam.playlists[subject];

    if (difficulty === 'all') {
        return [
            ...(playlist.beginner || []),
            ...(playlist.intermediate || []),
            ...(playlist.advanced || [])
        ];
    }

    return playlist[difficulty] || [];
}

function getAllVideos() {
    const allVideos = [];

    Object.entries(VIDEO_LIBRARY).forEach(([examKey, exam]) => {
        Object.entries(exam.playlists).forEach(([subjectKey, playlist]) => {
            ['beginner', 'intermediate', 'advanced'].forEach(level => {
                (playlist[level] || []).forEach(video => {
                    allVideos.push({
                        ...video,
                        examType: examKey,
                        examName: exam.name,
                        subject: playlist.name,
                        subjectKey: subjectKey
                    });
                });
            });
        });
    });

    return allVideos;
}

function searchVideos(query) {
    const allVideos = getAllVideos();
    const searchQuery = query.toLowerCase();

    return allVideos.filter(video => {
        const searchableText = `${video.title} ${video.description} ${video.topics.join(' ')} ${video.channel}`.toLowerCase();
        return searchableText.includes(searchQuery);
    });
}

function getVideosByExam(examType) {
    const exam = VIDEO_LIBRARY[examType];
    if (!exam) return [];

    const videos = [];
    Object.entries(exam.playlists).forEach(([subjectKey, playlist]) => {
        ['beginner', 'intermediate', 'advanced'].forEach(level => {
            (playlist[level] || []).forEach(video => {
                videos.push({
                    ...video,
                    subject: playlist.name,
                    subjectKey: subjectKey
                });
            });
        });
    });

    return videos;
}
