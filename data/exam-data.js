// Exam Data Structure for Government Exams Preparation Platform

window.EXAM_DATA = {
    upsc: {
        name: 'UPSC Civil Services',
        subjects: {
            history: {
                name: 'History',
                topics: ['Ancient India', 'Medieval India', 'Modern India', 'World History', 'Art & Culture'],
                questions: [
                    { id: 'h1', question: 'The Mauryan Empire reached its greatest extent under which ruler?', options: ['Chandragupta Maurya', 'Ashoka', 'Bindusara', 'Dasharatha'], correct: 1, explanation: 'Emperor Ashoka expanded the Mauryan Empire to its maximum territorial extent.', difficulty: 'easy' },
                    { id: 'h2', question: 'Which Mughal emperor abolished the Jizya tax?', options: ['Babur', 'Akbar', 'Jahangir', 'Shah Jahan'], correct: 1, explanation: 'Akbar abolished the Jizya as part of his policy of religious tolerance.', difficulty: 'medium' },
                    { id: 'h3', question: 'The Indian National Congress was founded in which year?', options: ['1857', '1885', '1905', '1920'], correct: 1, explanation: 'INC was founded in 1885 by A.O. Hume.', difficulty: 'easy' },
                    { id: 'h4', question: 'Who was the first Indian to become a member of British Parliament?', options: ['Dadabhai Naoroji', 'Surendranath Banerjee', 'Gopal Krishna Gokhale', 'Bal Gangadhar Tilak'], correct: 0, explanation: 'Dadabhai Naoroji was elected to the British Parliament in 1892.', difficulty: 'medium' },
                    { id: 'h5', question: 'The Quit India Movement was launched in which year?', options: ['1940', '1942', '1944', '1946'], correct: 1, explanation: 'Quit India Movement was launched on August 8, 1942.', difficulty: 'easy' }
                ]
            },
            geography: {
                name: 'Geography',
                topics: ['Physical Geography', 'Indian Geography', 'World Geography', 'Environment & Ecology'],
                questions: [
                    { id: 'g1', question: 'Which mountain range separates Europe from Asia?', options: ['Himalayas', 'Alps', 'Ural Mountains', 'Caucasus'], correct: 2, explanation: 'The Ural Mountains form the natural boundary between Europe and Asia.', difficulty: 'easy' },
                    { id: 'g2', question: 'The Western Ghats run parallel to which coast of India?', options: ['Eastern Coast', 'Western Coast', 'Northern Coast', 'Southern Coast'], correct: 1, explanation: 'The Western Ghats run parallel to the western coast of India.', difficulty: 'easy' },
                    { id: 'g3', question: 'Which is the largest river basin in India?', options: ['Ganga Basin', 'Brahmaputra Basin', 'Godavari Basin', 'Indus Basin'], correct: 0, explanation: 'Ganga basin is the largest river basin in India.', difficulty: 'medium' },
                    { id: 'g4', question: 'Which type of climate does most of India have?', options: ['Tropical', 'Monsoon', 'Temperate', 'Arid'], correct: 1, explanation: 'Most of India has monsoon type climate.', difficulty: 'easy' }
                ]
            },
            polity: {
                name: 'Polity & Constitution',
                topics: ['Constitution', 'Political System', 'Local Government', 'Rights & Duties'],
                questions: [
                    { id: 'p1', question: 'Which article of the Indian Constitution deals with Right to Equality?', options: ['Article 14', 'Article 19', 'Article 21', 'Article 32'], correct: 0, explanation: 'Article 14 guarantees equality before law.', difficulty: 'medium' },
                    { id: 'p2', question: 'How many members can be nominated to Rajya Sabha by President?', options: ['10', '12', '14', '15'], correct: 1, explanation: 'President can nominate 12 members to Rajya Sabha.', difficulty: 'easy' },
                    { id: 'p3', question: 'Who is the final interpreter of Indian Constitution?', options: ['President', 'Parliament', 'Supreme Court', 'Prime Minister'], correct: 2, explanation: 'Supreme Court is the guardian and final interpreter of the Constitution.', difficulty: 'easy' },
                    { id: 'p4', question: 'Which amendment lowered voting age from 21 to 18?', options: ['42nd', '52nd', '61st', '73rd'], correct: 2, explanation: '61st Amendment (1988) lowered voting age to 18.', difficulty: 'medium' }
                ]
            },
            economics: {
                name: 'Economics',
                topics: ['Indian Economy', 'Economic Development', 'Budget & Planning', 'International Economics'],
                questions: [
                    { id: 'e1', question: 'What does GDP stand for?', options: ['Gross Domestic Product', 'General Development Price', 'Global Domestic Price', 'Gross Development Product'], correct: 0, explanation: 'GDP stands for Gross Domestic Product.', difficulty: 'easy' },
                    { id: 'e2', question: 'Which organization controls monetary policy in India?', options: ['SEBI', 'RBI', 'Finance Ministry', 'NITI Aayog'], correct: 1, explanation: 'RBI controls monetary policy in India.', difficulty: 'easy' },
                    { id: 'e3', question: 'What is the current GST Council headed by?', options: ['PM', 'Finance Minister', 'RBI Governor', 'President'], correct: 1, explanation: 'GST Council is headed by Union Finance Minister.', difficulty: 'medium' }
                ]
            },
            science: {
                name: 'Science & Technology',
                topics: ['Physics', 'Chemistry', 'Biology', 'Technology', 'Space'],
                questions: [
                    { id: 's1', question: 'Which gas is most abundant in Earth\'s atmosphere?', options: ['Oxygen', 'Nitrogen', 'Carbon Dioxide', 'Hydrogen'], correct: 1, explanation: 'Nitrogen makes up about 78% of Earth\'s atmosphere.', difficulty: 'easy' },
                    { id: 's2', question: 'Which Indian mission successfully orbited Mars?', options: ['Chandrayaan-1', 'Mangalyaan', 'Astrosat', 'Gaganyaan'], correct: 1, explanation: 'Mangalyaan (Mars Orbiter Mission) successfully orbited Mars in 2014.', difficulty: 'easy' },
                    { id: 's3', question: 'What is the chemical formula of water?', options: ['H2O', 'CO2', 'NaCl', 'H2SO4'], correct: 0, explanation: 'Water is H2O - two hydrogen atoms and one oxygen atom.', difficulty: 'easy' }
                ]
            },
            essay: {
                name: 'Essay Writing',
                topics: ['Social Issues', 'Political Philosophy', 'Ethics', 'Abstract Topics'],
                questions: [
                    { id: 'es1', question: 'Essay writing primarily tests which skill?', options: ['Memory', 'Expression & Analysis', 'Speed', 'Vocabulary only'], correct: 1, explanation: 'Essays test expression, analysis, and coherent presentation of ideas.', difficulty: 'easy' },
                    { id: 'es2', question: 'Ideal word count for UPSC essay is approximately?', options: ['500-700', '800-1000', '1000-1200', '1200-1500'], correct: 2, explanation: 'UPSC essays are typically 1000-1200 words.', difficulty: 'medium' }
                ]
            },
            ethics: {
                name: 'Ethics & Integrity',
                topics: ['Ethics Basics', 'Aptitude', 'Integrity', 'Case Studies'],
                questions: [
                    { id: 'et1', question: 'Ethics primarily deals with?', options: ['Laws', 'Morality & Values', 'Politics', 'Economics'], correct: 1, explanation: 'Ethics deals with moral principles and values.', difficulty: 'easy' },
                    { id: 'et2', question: 'Integrity in governance means?', options: ['Wealth accumulation', 'Honesty & Consistency', 'Political power', 'Public speaking'], correct: 1, explanation: 'Integrity means honesty and consistency in actions.', difficulty: 'easy' }
                ]
            },
            currentAffairs: {
                name: 'Current Affairs',
                topics: ['National Events', 'International Events', 'Sports', 'Awards', 'Science News'],
                questions: [
                    { id: 'ca1', question: 'India\'s G20 Presidency was in which year?', options: ['2021', '2022', '2023', '2024'], correct: 2, explanation: 'India held G20 Presidency in 2023.', difficulty: 'easy' },
                    { id: 'ca2', question: 'Which is India\'s third moon mission?', options: ['Chandrayaan-1', 'Chandrayaan-2', 'Chandrayaan-3', 'Mangalyaan'], correct: 2, explanation: 'Chandrayaan-3 was launched in 2023.', difficulty: 'easy' }
                ]
            }
        }
    },

    ssc: {
        name: 'SSC (CGL, CHSL, MTS)',
        subjects: {
            reasoning: {
                name: 'Reasoning',
                topics: ['Logical Reasoning', 'Analytical Reasoning', 'Verbal Reasoning', 'Non-Verbal Reasoning'],
                questions: [
                    { id: 'r1', question: 'If A is brother of B, B is sister of C, C is father of D, how is D related to A?', options: ['Brother', 'Sister', 'Niece/Nephew', 'Cousin'], correct: 2, explanation: 'D is the child of C, who is sibling of A, so D is A\'s niece/nephew.', difficulty: 'medium' },
                    { id: 'r2', question: 'Find the odd one: 3, 7, 11, 14, 17', options: ['3', '7', '14', '17'], correct: 2, explanation: '14 is the odd one as others are prime numbers.', difficulty: 'easy' },
                    { id: 'r3', question: 'If BOOK = CPPL, then WORD = ?', options: ['XPSE', 'WPSD', 'YQTF', 'XQSE'], correct: 0, explanation: 'Each letter shifts by +1: W→X, O→P, R→S, D→E.', difficulty: 'medium' },
                    { id: 'r4', question: 'Complete: 2, 6, 12, 20, ?', options: ['28', '30', '32', '36'], correct: 1, explanation: 'Pattern: +4, +6, +8, +10. So 20+10=30.', difficulty: 'easy' },
                    { id: 'r5', question: 'Mirror image of AMBULANCE would be?', options: ['ECNALUBMA', 'Reversed horizontally', 'AMBULANCE', 'None'], correct: 1, explanation: 'Mirror image reverses text horizontally.', difficulty: 'easy' }
                ]
            },
            quantitative: {
                name: 'Quantitative Aptitude',
                topics: ['Number Systems', 'Algebra', 'Geometry', 'Data Interpretation', 'Arithmetic'],
                questions: [
                    { id: 'q1', question: 'If 40% of a number is 80, what is the number?', options: ['160', '180', '200', '220'], correct: 2, explanation: '40% of x = 80, so x = 200.', difficulty: 'easy' },
                    { id: 'q2', question: 'HCF of 24 and 36 is?', options: ['6', '12', '18', '24'], correct: 1, explanation: 'HCF of 24 and 36 is 12.', difficulty: 'easy' },
                    { id: 'q3', question: 'Simple Interest on Rs.1000 at 5% for 2 years?', options: ['Rs.50', 'Rs.100', 'Rs.150', 'Rs.200'], correct: 1, explanation: 'SI = (1000 × 5 × 2)/100 = Rs.100.', difficulty: 'easy' },
                    { id: 'q4', question: 'If a train travels 60 km in 1 hour, how long for 150 km?', options: ['2 hrs', '2.5 hrs', '3 hrs', '3.5 hrs'], correct: 1, explanation: 'Speed = 60 km/hr. Time = 150/60 = 2.5 hours.', difficulty: 'easy' },
                    { id: 'q5', question: 'Average of 10, 20, 30, 40, 50?', options: ['25', '30', '35', '40'], correct: 1, explanation: 'Sum = 150, Average = 150/5 = 30.', difficulty: 'easy' }
                ]
            },
            english: {
                name: 'English Language',
                topics: ['Grammar', 'Vocabulary', 'Comprehension', 'Sentence Correction'],
                questions: [
                    { id: 'en1', question: 'Choose the correct synonym for "Abundant":', options: ['Scarce', 'Plentiful', 'Limited', 'Rare'], correct: 1, explanation: 'Abundant means plentiful.', difficulty: 'easy' },
                    { id: 'en2', question: 'Antonym of "Ancient":', options: ['Old', 'Modern', 'Historic', 'Aged'], correct: 1, explanation: 'Ancient means old, opposite is modern.', difficulty: 'easy' },
                    { id: 'en3', question: 'Fill in: He ___ to school every day.', options: ['go', 'goes', 'going', 'gone'], correct: 1, explanation: 'Singular subject "He" takes "goes".', difficulty: 'easy' },
                    { id: 'en4', question: '"To burn the midnight oil" means:', options: ['Waste oil', 'Work late at night', 'Cook food', 'Light lamp'], correct: 1, explanation: 'This idiom means to work late into the night.', difficulty: 'medium' }
                ]
            },
            generalAwareness: {
                name: 'General Awareness',
                topics: ['History', 'Geography', 'Polity', 'Economics', 'Science'],
                questions: [
                    { id: 'gk1', question: 'Who is known as "Father of Indian Constitution"?', options: ['Mahatma Gandhi', 'B.R. Ambedkar', 'Jawaharlal Nehru', 'Sardar Patel'], correct: 1, explanation: 'Dr. B.R. Ambedkar is Father of Indian Constitution.', difficulty: 'easy' },
                    { id: 'gk2', question: 'Capital of India is?', options: ['Mumbai', 'Kolkata', 'New Delhi', 'Chennai'], correct: 2, explanation: 'New Delhi is the capital of India.', difficulty: 'easy' },
                    { id: 'gk3', question: 'Which is the longest river in India?', options: ['Ganga', 'Brahmaputra', 'Yamuna', 'Godavari'], correct: 0, explanation: 'Ganga (2525 km) is the longest river entirely in India.', difficulty: 'easy' }
                ]
            }
        }
    },

    banking: {
        name: 'Banking (IBPS, SBI, RBI)',
        subjects: {
            reasoning: {
                name: 'Reasoning Ability',
                topics: ['Logical Reasoning', 'Puzzles', 'Seating Arrangement', 'Blood Relations'],
                questions: [
                    { id: 'br1', question: 'In a code, BANK is written as CBML. How is LOAN written?', options: ['MPBO', 'MNBO', 'MPAN', 'LOBN'], correct: 0, explanation: 'Each letter shifts by +1: L→M, O→P, A→B, N→O.', difficulty: 'medium' },
                    { id: 'br2', question: 'A is sitting to the left of B. C is sitting to the right of B. Who is in the middle?', options: ['A', 'B', 'C', 'Cannot determine'], correct: 1, explanation: 'Position: A-B-C, so B is in the middle.', difficulty: 'easy' },
                    { id: 'br3', question: 'All cats are dogs. Some dogs are rats. Conclusion?', options: ['All cats are rats', 'Some cats are rats', 'No cats are rats', 'Some cats may be rats'], correct: 3, explanation: 'We cannot definitely conclude, only possibility exists.', difficulty: 'hard' }
                ]
            },
            quantitative: {
                name: 'Quantitative Aptitude',
                topics: ['Number Systems', 'Data Interpretation', 'Time & Work', 'Profit & Loss'],
                questions: [
                    { id: 'bq1', question: 'A marks goods 40% above CP but allows 20% discount. Profit %?', options: ['12%', '16%', '20%', '24%'], correct: 0, explanation: 'Let CP=100, MP=140, SP=140-28=112, Profit=12%.', difficulty: 'medium' },
                    { id: 'bq2', question: 'Find next: 2, 5, 10, 17, ?', options: ['24', '26', '28', '30'], correct: 1, explanation: 'Pattern: +3, +5, +7, +9. So 17+9=26.', difficulty: 'medium' },
                    { id: 'bq3', question: 'A can do work in 10 days, B in 15 days. Together in?', options: ['5 days', '6 days', '7 days', '8 days'], correct: 1, explanation: 'Combined rate = 1/10 + 1/15 = 1/6. Time = 6 days.', difficulty: 'medium' }
                ]
            },
            english: {
                name: 'English Language',
                topics: ['Grammar', 'Vocabulary', 'Reading Comprehension', 'Cloze Test'],
                questions: [
                    { id: 'be1', question: 'Choose correct: Neither Ram nor Shyam ___ coming.', options: ['is', 'are', 'were', 'have'], correct: 0, explanation: 'With neither...nor, verb agrees with nearest subject.', difficulty: 'medium' },
                    { id: 'be2', question: '"Break the ice" means:', options: ['Destroy ice', 'Start conversation', 'Get frozen', 'Stop talking'], correct: 1, explanation: 'This idiom means to start a conversation.', difficulty: 'easy' }
                ]
            },
            bankingAwareness: {
                name: 'Banking Awareness',
                topics: ['Banking Terms', 'RBI Functions', 'Banking History', 'Financial Institutions'],
                questions: [
                    { id: 'ba1', question: 'Full form of NEFT?', options: ['National Electronic Funds Transfer', 'New Electronic Fund Transaction', 'National Electric Finance Transfer', 'Net Electronic Fund Transfer'], correct: 0, explanation: 'NEFT = National Electronic Funds Transfer.', difficulty: 'easy' },
                    { id: 'ba2', question: 'RBI was established in which year?', options: ['1935', '1947', '1950', '1969'], correct: 0, explanation: 'RBI was established on April 1, 1935.', difficulty: 'easy' },
                    { id: 'ba3', question: 'What does CRR stand for?', options: ['Cash Reserve Ratio', 'Central Revenue Rate', 'Current Reserve Ratio', 'Cash Rate Regulation'], correct: 0, explanation: 'CRR = Cash Reserve Ratio.', difficulty: 'easy' },
                    { id: 'ba4', question: 'Which is NOT a function of RBI?', options: ['Issuing currency', 'Managing foreign exchange', 'Collecting income tax', 'Monetary policy'], correct: 2, explanation: 'Income tax collection is done by Income Tax Department.', difficulty: 'medium' }
                ]
            },
            computerAwareness: {
                name: 'Computer Awareness',
                topics: ['Computer Basics', 'Software', 'Internet', 'MS Office'],
                questions: [
                    { id: 'comp1', question: 'CPU stands for?', options: ['Central Processing Unit', 'Computer Personal Unit', 'Central Program Unit', 'Computer Processing Unit'], correct: 0, explanation: 'CPU = Central Processing Unit.', difficulty: 'easy' },
                    { id: 'comp2', question: 'Which is NOT an operating system?', options: ['Windows', 'Linux', 'MS Word', 'macOS'], correct: 2, explanation: 'MS Word is an application software, not an OS.', difficulty: 'easy' },
                    { id: 'comp3', question: 'RAM stands for?', options: ['Random Access Memory', 'Read Access Memory', 'Run Access Module', 'Random Allocated Memory'], correct: 0, explanation: 'RAM = Random Access Memory.', difficulty: 'easy' }
                ]
            }
        }
    },

    railway: {
        name: 'Railway (RRB, RPF)',
        subjects: {
            mathematics: {
                name: 'Mathematics',
                topics: ['Arithmetic', 'Algebra', 'Geometry', 'Mensuration'],
                questions: [
                    { id: 'rm1', question: 'Average of 5 numbers is 27. If one excluded, average is 25. Excluded number?', options: ['30', '32', '35', '37'], correct: 2, explanation: 'Sum of 5 = 135, Sum of 4 = 100. Excluded = 35.', difficulty: 'medium' },
                    { id: 'rm2', question: 'Area of square with side 5 cm?', options: ['20 sq cm', '25 sq cm', '30 sq cm', '35 sq cm'], correct: 1, explanation: 'Area = side² = 5² = 25 sq cm.', difficulty: 'easy' },
                    { id: 'rm3', question: 'If x + y = 10 and x - y = 4, find x:', options: ['5', '6', '7', '8'], correct: 2, explanation: 'Adding equations: 2x = 14, x = 7.', difficulty: 'easy' }
                ]
            },
            reasoning: {
                name: 'General Intelligence',
                topics: ['Analogies', 'Classification', 'Series', 'Coding-Decoding'],
                questions: [
                    { id: 'rr1', question: 'Find odd one: 3, 7, 11, 14, 17', options: ['3', '7', '14', '17'], correct: 2, explanation: '14 is odd as others are prime.', difficulty: 'easy' },
                    { id: 'rr2', question: 'Doctor : Patient :: Teacher : ?', options: ['Student', 'School', 'Book', 'Education'], correct: 0, explanation: 'Teacher teaches Student as Doctor treats Patient.', difficulty: 'easy' },
                    { id: 'rr3', question: 'Complete: A, C, E, G, ?', options: ['H', 'I', 'J', 'K'], correct: 1, explanation: 'Alternate letters: A, C, E, G, I.', difficulty: 'easy' }
                ]
            },
            generalScience: {
                name: 'General Science',
                topics: ['Physics', 'Chemistry', 'Biology'],
                questions: [
                    { id: 'rs1', question: 'Which gas do plants absorb from air?', options: ['Oxygen', 'Nitrogen', 'Carbon Dioxide', 'Hydrogen'], correct: 2, explanation: 'Plants absorb CO2 for photosynthesis.', difficulty: 'easy' },
                    { id: 'rs2', question: 'Unit of force is?', options: ['Joule', 'Newton', 'Watt', 'Pascal'], correct: 1, explanation: 'Force is measured in Newton (N).', difficulty: 'easy' },
                    { id: 'rs3', question: 'Blood is purified in which organ?', options: ['Heart', 'Liver', 'Kidney', 'Lungs'], correct: 2, explanation: 'Kidneys filter and purify blood.', difficulty: 'easy' }
                ]
            },
            generalAwareness: {
                name: 'General Awareness',
                topics: ['Current Affairs', 'Indian Railways', 'Geography', 'History'],
                questions: [
                    { id: 'rg1', question: 'Longest railway platform in India?', options: ['Gorakhpur', 'Kharagpur', 'Kollam', 'Hubballi'], correct: 0, explanation: 'Gorakhpur has the longest platform (1,366m).', difficulty: 'medium' },
                    { id: 'rg2', question: 'First train in India ran between?', options: ['Delhi-Agra', 'Mumbai-Thane', 'Kolkata-Delhi', 'Chennai-Bangalore'], correct: 1, explanation: 'First train ran between Mumbai and Thane in 1853.', difficulty: 'easy' },
                    { id: 'rg3', question: 'Headquarters of Indian Railways?', options: ['Mumbai', 'Delhi', 'Kolkata', 'Chennai'], correct: 1, explanation: 'Railway Board headquarters is in New Delhi.', difficulty: 'easy' }
                ]
            }
        }
    },

    state: {
        name: 'State Services',
        subjects: {
            stateHistory: {
                name: 'State History & Culture',
                topics: ['Ancient Period', 'Medieval Period', 'Freedom Movement', 'Culture'],
                questions: [
                    { id: 'sh1', question: 'State service exams focus on?', options: ['Only national history', 'State specific content', 'Only current affairs', 'International events'], correct: 1, explanation: 'State services have state-specific content.', difficulty: 'easy' }
                ]
            },
            stateGeography: {
                name: 'State Geography',
                topics: ['Physical Features', 'Climate', 'Districts', 'Resources'],
                questions: [
                    { id: 'sg1', question: 'State geography includes?', options: ['World geography only', 'State physical features', 'Space', 'None'], correct: 1, explanation: 'Focus is on state physical features.', difficulty: 'easy' }
                ]
            },
            generalStudies: {
                name: 'General Studies',
                topics: ['Polity', 'Economy', 'Science', 'Environment'],
                questions: [
                    { id: 'sgs1', question: 'GS paper covers?', options: ['Only science', 'Multiple subjects', 'Only history', 'Only geography'], correct: 1, explanation: 'GS covers multiple subjects.', difficulty: 'easy' }
                ]
            }
        }
    },

    defense: {
        name: 'Defense (NDA, CDS)',
        subjects: {
            mathematics: {
                name: 'Mathematics',
                topics: ['Algebra', 'Trigonometry', 'Calculus', 'Statistics', 'Geometry'],
                questions: [
                    { id: 'dm1', question: 'Value of sin²θ + cos²θ?', options: ['0', '1', '2', 'Depends on θ'], correct: 1, explanation: 'sin²θ + cos²θ = 1 is a fundamental identity.', difficulty: 'easy' },
                    { id: 'dm2', question: 'If log₁₀(100) = ?', options: ['1', '2', '10', '100'], correct: 1, explanation: 'log₁₀(100) = log₁₀(10²) = 2.', difficulty: 'easy' },
                    { id: 'dm3', question: 'Derivative of x² is?', options: ['x', '2x', 'x²', '2'], correct: 1, explanation: 'd/dx(x²) = 2x.', difficulty: 'medium' }
                ]
            },
            english: {
                name: 'English',
                topics: ['Grammar', 'Vocabulary', 'Comprehension', 'Usage'],
                questions: [
                    { id: 'de1', question: 'Synonym of "Brave":', options: ['Coward', 'Courageous', 'Timid', 'Weak'], correct: 1, explanation: 'Brave and courageous have similar meanings.', difficulty: 'easy' },
                    { id: 'de2', question: 'Passive voice of "He writes a letter":', options: ['A letter is written by him', 'A letter was written', 'A letter writes', 'He is writing'], correct: 0, explanation: 'Active → Passive: Object becomes subject.', difficulty: 'medium' }
                ]
            },
            generalKnowledge: {
                name: 'General Knowledge',
                topics: ['History', 'Geography', 'Polity', 'Science', 'Current Affairs'],
                questions: [
                    { id: 'dg1', question: 'Supreme Commander of Indian Armed Forces?', options: ['Prime Minister', 'President', 'Defense Minister', 'CDS'], correct: 1, explanation: 'President is Supreme Commander of Armed Forces.', difficulty: 'easy' },
                    { id: 'dg2', question: 'Which is NOT a wing of Indian Armed Forces?', options: ['Army', 'Navy', 'Air Force', 'Police'], correct: 3, explanation: 'Police is not part of armed forces.', difficulty: 'easy' }
                ]
            },
            defenseAwareness: {
                name: 'Defense Awareness',
                topics: ['Indian Army', 'Indian Navy', 'Indian Air Force', 'Defense News'],
                questions: [
                    { id: 'da1', question: 'Indian Army Day is celebrated on?', options: ['January 15', 'January 26', 'August 15', 'December 7'], correct: 0, explanation: 'Army Day is on January 15.', difficulty: 'easy' },
                    { id: 'da2', question: 'HQ of Indian Navy is in?', options: ['Delhi', 'Mumbai', 'Kolkata', 'Kochi'], correct: 0, explanation: 'Naval HQ is in New Delhi.', difficulty: 'medium' },
                    { id: 'da3', question: 'First Indian to win Param Vir Chakra?', options: ['Major Somnath Sharma', 'Captain Vikram Batra', 'Lance Naik Albert Ekka', 'Subedar Joginder Singh'], correct: 0, explanation: 'Major Somnath Sharma was first PVC recipient.', difficulty: 'medium' }
                ]
            }
        }
    }
};

// Syllabus Data - Comprehensive Competition-Based Syllabus
window.SYLLABUS_DATA = {
    upsc: {
        subjects: ['History', 'Geography', 'Polity', 'Economy', 'Science & Technology', 'Environment', 'Ethics', 'Current Affairs'],
        yearRanges: {
            '2024': {
                history: {
                    topics: ['Ancient India: Indus Valley, Vedic Period, Maurya & Gupta Empires', 'Medieval India: Delhi Sultanate, Mughal Empire, Bhakti & Sufi Movements', 'Modern India: 1857 Revolt, Freedom Struggle, Gandhi Era', 'World History: Industrial Revolution, World Wars, Colonialism', 'Art & Culture: Indian Architecture, Dance, Music, Festivals'],
                    changes: 'Increased focus on Art & Culture, tribal history added'
                },
                geography: {
                    topics: ['Physical Geography: Geomorphology, Climatology, Oceanography', 'Indian Geography: Physiography, Drainage, Climate, Soil', 'Human Geography: Population, Urbanization, Migration', 'Economic Geography: Agriculture, Industries, Trade', 'Environmental Geography: Climate Change, Biodiversity, Conservation'],
                    changes: 'Climate change and disaster management given more weightage'
                },
                polity: {
                    topics: ['Constitutional Framework: Preamble, Fundamental Rights, DPSPs', 'Union & State Government: Parliament, Executive, Judiciary', 'Federalism: Centre-State Relations, Interstate Councils', 'Local Governance: Panchayati Raj, Municipalities, 73rd/74th Amendments', 'Constitutional Bodies: Election Commission, CAG, UPSC'],
                    changes: 'Electoral reforms and judicial activism emphasized'
                },
                economy: {
                    topics: ['Indian Economy Overview: GDP, Growth, Development', 'Planning & NITI Aayog: Five Year Plans, SDGs', 'Fiscal Policy: Budget, Taxation, GST, Public Debt', 'Monetary Policy: RBI, Inflation, Banking Reforms', 'External Sector: Trade, BoP, Foreign Investment'],
                    changes: 'Digital economy, cryptocurrency regulations added'
                },
                ethics: {
                    topics: ['Ethics & Human Interface: Attitude, Aptitude, Emotional Intelligence', 'Public Administration Ethics: Code of Conduct, Accountability', 'Governance & Probity: Transparency, RTI, Citizens Charters', 'Case Studies: Ethical Dilemmas, Decision Making'],
                    changes: 'AI ethics and data privacy included'
                }
            },
            '2023': {
                history: { topics: ['Similar to 2024 with emphasis on Freedom Struggle'], changes: 'Partition history and tribal movements added' },
                geography: { topics: ['Physical and Human Geography'], changes: 'SDG mapping introduced' },
                polity: { topics: ['Constitutional provisions and governance'], changes: 'Anti-defection law focus' }
            },
            '2020-2022': { general: 'COVID-19 impact on governance, economy, healthcare. Digital India initiatives. NEP 2020 implementation.' },
            '2015-2019': { general: 'Ethics paper refinements. Essay paper restructured. Optional subjects syllabus updated.' },
            '2010-2014': { general: 'CSAT introduction (2011). Negative marking introduced. Interview marks reduced from 300 to 275.' }
        }
    },
    ssc: {
        subjects: ['General Intelligence & Reasoning', 'Quantitative Aptitude', 'English Language', 'General Awareness'],
        yearRanges: {
            '2024': {
                reasoning: {
                    topics: ['Verbal Reasoning: Analogies, Classification, Series, Coding-Decoding, Blood Relations', 'Non-Verbal Reasoning: Paper Folding, Mirror Image, Water Image, Embedded Figures, Pattern Completion', 'Logical Reasoning: Statement-Conclusion, Syllogism, Venn Diagrams, Assertions', 'Analytical Reasoning: Seating Arrangement, Ranking, Direction Sense'],
                    changes: 'Data sufficiency questions added, puzzle difficulty increased'
                },
                quantitative: {
                    topics: ['Arithmetic: Percentage, Ratio, Profit-Loss, SI/CI, Time-Work, Speed-Distance', 'Algebra: Linear Equations, Quadratic Equations', 'Geometry: Triangles, Circles, Quadrilaterals, Mensuration', 'Trigonometry: Heights and Distances, Identities', 'Data Interpretation: Bar, Pie, Line Charts, Tables'],
                    changes: 'DI section expanded, calculation-heavy problems reduced'
                },
                english: {
                    topics: ['Grammar: Tenses, Voice, Narration, Subject-Verb Agreement, Articles', 'Vocabulary: Synonyms, Antonyms, One-Word Substitution, Idioms, Phrases', 'Comprehension: Reading Passages, Cloze Test, Para Jumbles', 'Error Detection: Spotting Errors, Sentence Improvement, Fill in the Blanks'],
                    changes: 'Reading comprehension passages lengthened'
                },
                generalAwareness: {
                    topics: ['History: Ancient, Medieval, Modern India, Freedom Struggle', 'Geography: India and World, Climate, Rivers, Mountains', 'Polity: Constitution, Parliament, Judiciary', 'Economics: Budget, Banking, Current Schemes', 'Science: Physics, Chemistry, Biology basics', 'Current Affairs: National & International Events'],
                    changes: 'Static GK weightage increased, current affairs pattern standardized'
                }
            },
            '2023': {
                reasoning: { topics: ['Standard verbal and non-verbal reasoning'], changes: 'New puzzle types introduced' },
                quantitative: { topics: ['All arithmetic and geometry topics'], changes: 'Trigonometry expanded' }
            },
            '2020-2022': { general: 'Computer-based testing standardized. Normalization process refined. Tier structure maintained (Tier I, II, III, IV).' },
            '2015-2019': { general: 'Descriptive paper in Tier III introduced for CGL. MTS exam pattern revised. Typing test for LDC/DEO.' }
        }
    },
    banking: {
        subjects: ['Reasoning Ability', 'Quantitative Aptitude', 'English Language', 'Banking Awareness', 'Computer Knowledge'],
        yearRanges: {
            '2024': {
                reasoning: {
                    topics: ['Puzzles: Linear, Circular, Square Seating Arrangement', 'Coding-Decoding: New Pattern, Letter/Number Based', 'Syllogism: Possibility Cases, Reverse Syllogism', 'Blood Relations: Coded Blood Relations, Family Tree', 'Inequalities: Coded Inequalities, Direct/Indirect', 'Input-Output: Word/Number Arrangement Machines'],
                    changes: 'High-level puzzles dominate, speed more critical'
                },
                quantitative: {
                    topics: ['Data Interpretation: Pie, Bar, Line, Tabular, Caselet, Missing DI', 'Arithmetic: Percentage, Ratio, Profit-Loss, Average, Mixture', 'Number Series: Wrong Number, Missing Number, New Pattern', 'Quadratic Equations: Relation Between Roots', 'Data Sufficiency: Statement-Based Questions'],
                    changes: 'Calculation-intensive DI, approximation questions reduced'
                },
                bankingAwareness: {
                    topics: ['RBI: Functions, Monetary Policy, Rates (Repo, Reverse Repo, CRR, SLR)', 'Banking Terms: NEFT, RTGS, IMPS, UPI, SWIFT', 'Financial Institutions: NABARD, SIDBI, EXIM Bank, NHB', 'Government Schemes: PM-KISAN, PMJDY, MUDRA, Stand-Up India', 'Insurance: IRDAI, Types of Insurance, LIC, GIC', 'Acts: Banking Regulation Act, RBI Act, NI Act, FEMA, PMLA'],
                    changes: 'Digital banking, fintech, CBDC (Digital Rupee) added'
                },
                computerAwareness: {
                    topics: ['Computer Fundamentals: Hardware, Software, Memory Types', 'Operating Systems: Windows, Linux Basics', 'MS Office: Word, Excel, PowerPoint', 'Internet & Networking: Protocols, Security, Email', 'Database: DBMS Basics, SQL Commands', 'Cybersecurity: Threats, Firewalls, Encryption'],
                    changes: 'Cloud computing, AI/ML basics introduced'
                }
            },
            '2023': {
                bankingAwareness: { topics: ['Banking fundamentals and current affairs'], changes: 'Account Aggregator framework added' },
                reasoning: { topics: ['Standard puzzle and arrangement types'], changes: 'Floor-based puzzles popular' }
            },
            '2020-2022': { general: 'IBPS calendar shifted. Sectional timing introduced (20 min per section). Provisional allotment process streamlined.' }
        }
    },
    railway: {
        subjects: ['Mathematics', 'General Intelligence & Reasoning', 'General Science', 'General Awareness'],
        yearRanges: {
            '2024': {
                mathematics: {
                    topics: ['Number System: LCM, HCF, Simplification', 'Percentage, Ratio & Proportion, Average', 'Profit & Loss, Discount, SI/CI', 'Time & Work, Time-Speed-Distance, Pipes & Cisterns', 'Geometry: Triangles, Circles, Mensuration', 'Algebra: Linear Equations, Identities', 'Trigonometry: Basic Ratios, Heights & Distances'],
                    changes: 'Mensuration weightage increased, more application-based problems'
                },
                reasoning: {
                    topics: ['Analogies: Word, Number, Letter Based', 'Classification: Odd One Out', 'Series: Number, Letter, Alphanumeric', 'Coding-Decoding: Letter Shift, Reverse Coding', 'Blood Relations & Direction Sense', 'Calendar & Clock: Days, Angle Problems', 'Venn Diagrams: Logical Representation'],
                    changes: 'Non-verbal section expanded with figure-based questions'
                },
                generalScience: {
                    topics: ['Physics: Motion, Force, Energy, Light, Sound, Electricity, Magnetism', 'Chemistry: Elements, Compounds, Acids-Bases, Metals, Organic Chemistry Basics', 'Biology: Cell, Human Body Systems, Diseases, Nutrition, Ecology', 'Applied Science: Inventions, Scientific Instruments, Space Science'],
                    changes: 'Application-based questions, recent scientific discoveries added'
                },
                generalAwareness: {
                    topics: ['Indian Railways: History, Zones, Important Trains, Recent Projects', 'Indian Politics: Constitution, Parliament, President, PM', 'Indian History: Ancient, Medieval, Modern, Freedom Movement', 'World Geography: Continents, Countries, Capitals, Rivers', 'Current Affairs: National & International, Sports, Awards'],
                    changes: 'Railway-specific current affairs (Vande Bharat, Kavach, etc.)'
                }
            },
            '2023': {
                generalScience: { topics: ['Physics, Chemistry, Biology basics'], changes: 'COVID-related health science added' },
                mathematics: { topics: ['Standard arithmetic and geometry'], changes: 'DI introduced in some positions' }
            },
            '2020-2022': { general: 'RRB NTPC and Group D exams conducted after COVID delay. CBT-1 and CBT-2 pattern. PET/PST for Group D.' }
        }
    },
    state: {
        subjects: ['State History & Culture', 'State Geography', 'General Studies', 'Current Affairs'],
        yearRanges: {
            '2024': {
                stateHistory: {
                    topics: ['Ancient Period: Archaeological Sites, Dynasties, Inscriptions', 'Medieval Period: Regional Kingdoms, Architecture, Literature', 'Modern Period: Colonial Impact, Reform Movements, Role in Freedom Struggle', 'Folk Culture: Dance, Music, Festivals, Art Forms', 'Heritage: UNESCO Sites, Monuments, Traditional Crafts'],
                    changes: 'Tribal history, folk traditions given more emphasis'
                },
                stateGeography: {
                    topics: ['Physical Features: Rivers, Mountains, Plateaus, Plains', 'Climate & Rainfall: Monsoon Patterns, Weather', 'Natural Resources: Minerals, Forests, Soil Types', 'Agriculture: Major Crops, Irrigation, Green Revolution Impact', 'Industries: Major Industrial Areas, MSMEs', 'Demographics: Population, Urbanization, Migration'],
                    changes: 'Climate change impact on state, disaster management added'
                },
                generalStudies: {
                    topics: ['Indian Polity: Federal Structure, State Legislature, Local Bodies', 'Indian Economy: State Budget, Central Schemes in State', 'Science & Technology: Applications in Agriculture, Health', 'Environment: Pollution, Conservation, Wildlife in State'],
                    changes: 'State-specific schemes and their impact emphasized'
                }
            },
            '2023': {
                stateHistory: { topics: ['State-specific historical events'], changes: 'Freedom fighters of state highlighted' },
                stateGeography: { topics: ['Physical and economic geography'], changes: 'New district formations covered' }
            },
            '2020-2022': { general: 'State PSC patterns aligned with UPSC. Online exam introduced in many states. Interview process revised.' }
        }
    },
    defense: {
        subjects: ['Mathematics', 'English', 'General Knowledge', 'Science'],
        yearRanges: {
            '2024': {
                mathematics: {
                    topics: ['Algebra: Complex Numbers, Quadratic Equations, Sequences & Series, Binomial Theorem', 'Matrices & Determinants: Operations, Properties, Solutions of Linear Equations', 'Trigonometry: Identities, Inverse Functions, Heights & Distances', 'Calculus: Limits, Differentiation, Integration, Applications', 'Geometry: 2D & 3D, Conic Sections, Coordinate Geometry', 'Statistics & Probability: Mean, Median, Mode, Basic Probability'],
                    changes: 'Calculus weightage increased, 3D geometry more prominent'
                },
                english: {
                    topics: ['Grammar: Tenses, Voice, Narration, Subject-Verb Agreement, Prepositions', 'Vocabulary: Synonyms, Antonyms, Spelling, Word Usage', 'Comprehension: Passage Reading, Inference, Summary', 'Composition: Essay Writing, Précis, Letter Writing', 'Error Detection: Sentence Correction, Paragraph Ordering'],
                    changes: 'Descriptive section in CDS emphasized'
                },
                generalKnowledge: {
                    topics: ['History: Indian History, World Wars, Military History', 'Geography: India & World, Maps, Climate', 'Polity: Constitution, Defense Organization, Parliament', 'Economics: Basic Concepts, Indian Economy Overview', 'Current Affairs: National, International, Sports, Defense News', 'Defense Awareness: Indian Armed Forces, Ranks, Commands, Weapons Systems, Recent Operations'],
                    changes: 'Agnipath scheme, defense modernization added'
                },
                science: {
                    topics: ['Physics: Mechanics, Optics, Thermodynamics, Electricity, Modern Physics', 'Chemistry: Physical, Inorganic, Organic Chemistry Basics', 'Biology: Cell, Human Physiology, Genetics', 'General Science: Inventions, Space Missions, Technology'],
                    changes: 'ISRO missions, defense technology focus increased'
                }
            },
            '2023': {
                generalKnowledge: { topics: ['Standard GK with defense focus'], changes: 'Atmanirbhar Bharat in defense sector covered' },
                mathematics: { topics: ['NDA/CDS level mathematics'], changes: 'Application-based problems increased' }
            },
            '2020-2022': { general: 'NDA exam pattern: Math (300), GAT (600). CDS: English, GK, Math (100 each). SSB interview process unchanged. Physical standards maintained.' }
        }
    }
};

// Helper function to get random questions with uniqueness guarantee
function getRandomQuestions(examType, subject, count = 10, difficulty = 'all') {
    const exam = window.EXAM_DATA[examType];
    if (!exam || !exam.subjects || !exam.subjects[subject]) return [];

    let allSubjectQuestions = [...exam.subjects[subject].questions];
    let questions = [];

    // Filter by difficulty if specified
    if (difficulty !== 'all') {
        questions = allSubjectQuestions.filter(q => q.difficulty === difficulty);
    } else {
        questions = [...allSubjectQuestions];
    }

    // 1. First priority: Use Real Questions matching difficulty
    // Shuffle unique real questions
    questions = questions.sort(() => Math.random() - 0.5);

    // If we have enough, just return
    if (questions.length >= count) {
        return questions.slice(0, count);
    }

    // 2. Second priority: Fallback to OTHER difficulties if we ran out of specific difficulty questions
    // This avoids "Question Gone" by serving at least SOME real content
    if (difficulty !== 'all' && questions.length < count) {
        const remainingNeeded = count - questions.length;
        const potentialFallbacks = allSubjectQuestions.filter(q => q.difficulty !== difficulty);

        // Shuffle fallbacks
        const shuffledFallbacks = potentialFallbacks.sort(() => Math.random() - 0.5);

        // Add as many unique fallbacks as needed
        questions = [...questions, ...shuffledFallbacks.slice(0, remainingNeeded)];
    }

    // If we STILL don't have enough (pool exhausted completely), generate smart procedural questions
    if (questions.length < count) {
        const needed = count - questions.length;
        const subjectData = exam.subjects[subject];
        const subjectName = subjectData.name;
        const topics = subjectData.topics || [];

        for (let i = 0; i < needed; i++) {
            const uniqueId = `gen_${Date.now()}_${i}`;
            const mockParams = generateSubjectSpecificQuestion(subjectName, i + 1, topics);

            const mockDiff = difficulty === 'all'
                ? ['easy', 'medium', 'hard'][Math.floor(Math.random() * 3)]
                : difficulty;

            questions.push({
                id: uniqueId,
                question: mockParams.question,
                options: mockParams.options,
                correct: mockParams.correct,
                explanation: mockParams.explanation,
                difficulty: mockDiff
            });
        }
    }

    // Reshuffle so real and mock questions are mixed
    return questions.sort(() => Math.random() - 0.5);
}

// Improved generator helper
function generateSubjectSpecificQuestion(subjectName, num, topics = []) {
    const s = subjectName.toLowerCase();

    const createQ = (q, correct, distractors, exp) => {
        const options = [correct, ...distractors];
        // Shuffle options and track correct index
        for (let i = options.length - 1; i > 0; i--) {
            const j = Math.floor(Math.random() * (i + 1));
            [options[i], options[j]] = [options[j], options[i]];
        }
        const correctIdx = options.indexOf(correct);
        return { question: q, options, correct: correctIdx, explanation: exp };
    };

    // --- MATH & QUANT ---
    if (s.includes('math') || s.includes('quant')) {
        const type = Math.random();
        if (type > 0.5) {
            // Arithmetic
            const v1 = Math.floor(Math.random() * 50) + 1;
            const v2 = Math.floor(Math.random() * 20) + 1;
            const ans = v1 + v2;
            return createQ(`Solve: ${v1} + ${v2} = ?`, String(ans), [String(ans + 1), String(ans - 1), String(ans + 10)], `Result is ${ans}`);
        } else {
            // Percentages
            const base = (Math.floor(Math.random() * 20) + 1) * 10; // 10, 20... 200
            const pct = [10, 20, 25, 50][Math.floor(Math.random() * 4)];
            const ans = (base * pct) / 100;
            return createQ(`What is ${pct}% of ${base}?`, String(ans), [String(ans + 5), String(ans * 2), String(ans / 2)], `Calculation: (${base} * ${pct}) / 100 = ${ans}`);
        }
    }

    // --- REASONING ---
    if (s.includes('reasoning') || s.includes('intelligence')) {
        const type = Math.random();
        if (type < 0.33) {
            // Number Series
            const start = Math.floor(Math.random() * 10) + 1;
            const step = Math.floor(Math.random() * 5) + 2;
            const ser = [start, start + step, start + step * 2, start + step * 3];
            const next = start + step * 4;
            return createQ(`Complete: ${ser.join(', ')}, ?`, String(next), [String(next + 1), String(next - 1), String(next + step + 1)], `Add ${step} each time.`);
        } else if (type < 0.66) {
            // Coding Decoding
            const shift = Math.floor(Math.random() * 3) + 1;
            const letter = String.fromCharCode(65 + Math.floor(Math.random() * 10)); // A-J
            const coded = String.fromCharCode(letter.charCodeAt(0) + shift);
            return createQ(`If '${letter}' is coded as '${coded}' (Shift +${shift}), how is '${String.fromCharCode(letter.charCodeAt(0) + 2)}' coded?`,
                String.fromCharCode(letter.charCodeAt(0) + 2 + shift),
                [String.fromCharCode(letter.charCodeAt(0) + 2 + shift + 1), String.fromCharCode(letter.charCodeAt(0) + 2 - 1), "X"],
                `Same shift +${shift} applies.`);
        } else {
            // Odd One Out
            const w1 = "Apple";
            const w2 = "Banana";
            const w3 = "Carrot"; // Vegetable
            const w4 = "Grape";
            return createQ(`Find the odd one out:`, w3, [w1, w2, w4], `${w3} is a vegetable, others are fruits.`);
        }
    }

    // --- ENGLISH ---
    if (s.includes('english')) {
        const vocab = [
            { w: "Abundant", s: "Plentiful", a: "Scarce", d1: "Moderate", d2: "Average" },
            { w: "Benevolent", s: "Kind", a: "Malevolent", d1: "Neutral", d2: "Indifferent" },
            { w: "Concise", s: "Brief", a: "Verbose", d1: "Unclear", d2: "Detailed" },
            { w: "Diligent", s: "Hardworking", a: "Lazy", d1: "Average", d2: "Moderate" },
            { w: "Eloquent", s: "Articulate", a: "Inarticulate", d1: "Silent", d2: "Reserved" },
            { w: "Frugal", s: "Thrifty", a: "Extravagant", d1: "Generous", d2: "Wealthy" },
            { w: "Gregarious", s: "Sociable", a: "Introverted", d1: "Quiet", d2: "Reserved" },
            { w: "Hostile", s: "Unfriendly", a: "Friendly", d1: "Neutral", d2: "Passive" }
        ];
        const item = vocab[Math.floor(Math.random() * vocab.length)];

        if (Math.random() > 0.5) {
            return createQ(`Select the synonym of '${item.w}':`, item.s, [item.a, item.d1, item.d2], `${item.s} means the same as ${item.w}.`);
        } else {
            return createQ(`Select the antonym of '${item.w}':`, item.a, [item.s, item.d1, item.d2], `${item.a} is the opposite of ${item.w}.`);
        }
    }

    // --- GENERAL AWARENESS / HISTORY / ETC ---
    const gkQuestions = [
        { q: "Which river is known as the 'Sorrow of Bengal'?", a: "Damodar", d: ["Ganga", "Brahmaputra", "Hooghly"], e: "Damodar is called Sorrow of Bengal due to frequent floods." },
        { q: "Who founded the Indian National Congress?", a: "A.O. Hume", d: ["Mahatma Gandhi", "Jawaharlal Nehru", "Dadabhai Naoroji"], e: "Allan Octavian Hume founded INC in 1885." },
        { q: "Which is the largest planet in our solar system?", a: "Jupiter", d: ["Saturn", "Neptune", "Uranus"], e: "Jupiter is the largest planet." },
        { q: "The Constitution of India came into effect on?", a: "26 January 1950", d: ["15 August 1947", "26 November 1949", "30 January 1948"], e: "Republic Day celebrates Constitution coming into force." },
        { q: "Which vitamin is produced by human skin when exposed to sunlight?", a: "Vitamin D", d: ["Vitamin A", "Vitamin C", "Vitamin B12"], e: "Sunlight triggers Vitamin D synthesis in skin." },
        { q: "The Battle of Plassey was fought in which year?", a: "1757", d: ["1764", "1857", "1600"], e: "Battle of Plassey (1757) established British rule." },
        { q: "Which gas is used in fire extinguishers?", a: "Carbon Dioxide", d: ["Oxygen", "Nitrogen", "Hydrogen"], e: "CO2 displaces oxygen to extinguish fires." },
        { q: "Who wrote 'Discovery of India'?", a: "Jawaharlal Nehru", d: ["Mahatma Gandhi", "Rabindranath Tagore", "B.R. Ambedkar"], e: "Nehru wrote it while imprisoned at Ahmednagar Fort." }
    ];
    const gk = gkQuestions[Math.floor(Math.random() * gkQuestions.length)];
    return createQ(gk.q, gk.a, gk.d, gk.e);
}

// Helper function to get subject list
function getSubjects(examType) {
    const exam = window.EXAM_DATA[examType];
    if (!exam || !exam.subjects) return [];

    return Object.entries(exam.subjects).map(([key, value]) => ({
        id: key,
        name: value.name,
        topicCount: value.topics.length,
        questionCount: value.questions.length
    }));
}

// Helper function to get subjects with study materials
function getSubjectsWithMaterials(examType) {
    if (typeof STUDY_MATERIALS === 'undefined' || !STUDY_MATERIALS[examType]) return [];

    return Object.entries(STUDY_MATERIALS[examType].subjects).map(([key, val]) => {
        const totalCount = (val.beginner ? val.beginner.length : 0) +
            (val.intermediate ? val.intermediate.length : 0) +
            (val.advanced ? val.advanced.length : 0);
        return {
            id: key,
            name: val.name,
            totalCount: totalCount
        };
    });
}

// Helper function to get subjects with videos
function getSubjectsWithVideos(examType) {
    if (typeof VIDEO_LIBRARY === 'undefined' || !VIDEO_LIBRARY[examType]) return [];

    // VIDEO_LIBRARY uses 'playlists' instead of 'subjects'
    const subjectsObj = VIDEO_LIBRARY[examType].playlists || VIDEO_LIBRARY[examType].subjects;
    if (!subjectsObj) return [];

    return Object.entries(subjectsObj).map(([key, val]) => {
        const totalCount = (val.beginner ? val.beginner.length : 0) +
            (val.intermediate ? val.intermediate.length : 0) +
            (val.advanced ? val.advanced.length : 0);
        return {
            id: key,
            name: val.name,
            totalCount: totalCount
        };
    });
}
