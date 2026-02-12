package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// Question represents a quiz question
type Question struct {
	ID          string   `json:"id"`
	Question    string   `json:"question"`
	Options     []string `json:"options"`
	Correct     int      `json:"correct"`
	Explanation string   `json:"explanation"`
	Difficulty  string   `json:"difficulty"`
}

// StudyMaterial represents learning content
type StudyMaterial struct {
	ID            string   `json:"id"`
	Title         string   `json:"title"`
	Description   string   `json:"description"`
	Topics        []string `json:"topics"`
	Content       string   `json:"content"`
	Difficulty    string   `json:"difficulty"`
	EstimatedTime string   `json:"estimatedTime"`
}

// Video represents a video resource
type Video struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	YoutubeID   string `json:"youtubeId"`
	Channel     string `json:"channel"`
	Duration    string `json:"duration"`
	Views       int    `json:"views"`
	Difficulty  string `json:"difficulty"`
}

func main() {
	// Load environment variables
	if err := godotenv.Load("h:/Project/Prject/AI/backend/.env"); err != nil {
		log.Println("Warning: .env file not found, using system environment")
	}

	// Connect to database
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL not set")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	log.Println("✓ Connected to database")

	// Start migration
	tx, err := db.Begin()
	if err != nil {
		log.Fatal("Failed to start transaction:", err)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			log.Fatal("Migration failed:", r)
		}
	}()

	// Migrate Questions
	log.Println("\n== Migrating Questions ==")
	if err := migrateQuestions(tx); err != nil {
		tx.Rollback()
		log.Fatal("Failed to migrate questions:", err)
	}

	// Migrate Study Materials
	log.Println("\n== Migrating Study Materials ==")
	if err := migrateMaterials(tx); err != nil {
		tx.Rollback()
		log.Fatal("Failed to migrate materials:", err)
	}

	// Migrate Videos
	log.Println("\n== Migrating Videos ==")
	if err := migrateVideos(tx); err != nil {
		tx.Rollback()
		log.Fatal("Failed to migrate videos:", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		log.Fatal("Failed to commit transaction:", err)
	}

	log.Println("\n✅ Migration completed successfully!")
	log.Println("\nNext steps:")
	log.Println("1. Restart the backend server")
	log.Println("2. Hard refresh the frontend (Ctrl+Shift+R)")
	log.Println("3. Test all content pages")
}

func migrateQuestions(tx *sql.Tx) error {
	// Sample enhanced questions for UPSC History
	questions := []struct {
		ExamType string
		Subject  string
		Question Question
	}{
		{
			ExamType: "upsc",
			Subject:  "history",
			Question: Question{
				ID:          "h1_upsc",
				Question:    "The Mauryan Empire reached its greatest extent under which ruler?",
				Options:     []string{"Chandragupta Maurya", "Ashoka", "Bindusara", "Dasharatha"},
				Correct:     1,
				Explanation: "Emperor Ashoka (268-232 BCE) expanded the Mauryan Empire to its maximum territorial extent, covering almost the entire Indian subcontinent except the southern tip. After the bloody Kalinga War in 261 BCE, he embraced Buddhism and adopted a policy of dhamma.",
				Difficulty:  "easy",
			},
		},
		{
			ExamType: "upsc",
			Subject:  "history",
			Question: Question{
				ID:          "h2_upsc",
				Question:    "Which Mughal emperor abolished the Jizya tax?",
				Options:     []string{"Babur", "Akbar", "Jahangir", "Shah Jahan"},
				Correct:     1,
				Explanation: "Emperor Akbar abolished the Jizya (poll tax on non-Muslims) in 1564 as part of his policy of Sulh-e-Kul (universal tolerance). This was a significant step in his efforts to create a unified empire with religious harmony. The tax was later reimposed by Aurangzeb in 1679.",
				Difficulty:  "medium",
			},
		},
		{
			ExamType: "upsc",
			Subject:  "geography",
			Question: Question{
				ID:          "g1_upsc",
				Question:    "Which mountain range separates Europe from Asia?",
				Options:     []string{"Himalayas", "Alps", "Ural Mountains", "Caucasus"},
				Correct:     2,
				Explanation: "The Ural Mountains form the natural boundary between Europe and Asia, running approximately 2,500 km from the Arctic Ocean to the Ural River. The continental divide at the Urals is a significant geographical feature in understanding Eurasia's physical geography.",
				Difficulty:  "easy",
			},
		},
		{
			ExamType: "ssc",
			Subject:  "reasoning",
			Question: Question{
				ID:          "r1_ssc",
				Question:    "If A is brother of B, B is sister of C, C is father of D, how is D related to A?",
				Options:     []string{"Brother", "Sister", "Niece/Nephew", "Cousin"},
				Correct:     2,
				Explanation: "D is the child of C. C is a sibling of A and B. Therefore, D is A's niece or nephew. Blood relation questions require careful analysis of each relationship step by step.",
				Difficulty:  "medium",
			},
		},
		{
			ExamType: "ssc",
			Subject:  "quantitative",
			Question: Question{
				ID:          "q1_ssc",
				Question:    "If 40% of a number is 80, what is the number?",
				Options:     []string{"160", "180", "200", "220"},
				Correct:     2,
				Explanation: "Let the number be x. Then 40% of x = 80. So (40/100) × x = 80. Therefore x = 80 × (100/40) = 200. Alternatively, use the formula: Number = (Given value × 100) / Percentage.",
				Difficulty:  "easy",
			},
		},
	}

	stmt, err := tx.Prepare(`
		INSERT INTO questions (exam_type, subject, question, options, correct_index, explanation, difficulty)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for _, q := range questions {
		optionsJSON, _ := json.Marshal(q.Question.Options)
		_, err := stmt.Exec(
			q.ExamType,
			q.Subject,
			q.Question.Question,
			optionsJSON,
			q.Question.Correct,
			q.Question.Explanation,
			q.Question.Difficulty,
		)
		if err != nil {
			return fmt.Errorf("failed to insert question: %v", err)
		}
		count++
	}

	log.Printf("✓ Migrated %d questions", count)
	return nil
}

func migrateMaterials(tx *sql.Tx) error {
	materials := []struct {
		ExamType string
		Subject  string
		Material StudyMaterial
	}{
		{
			ExamType: "upsc",
			Subject:  "history",
			Material: StudyMaterial{
				ID:            "hist_b1",
				Title:         "Ancient India: Indus Valley to Mauryas",
				Description:   "Comprehensive chronological guide from Pre-Harappan era to the decline of Mauryas",
				Topics:        []string{"Indus Valley Civilization", "Vedic Age", "Rise of Magadha", "Mauryan Administration"},
				Content:       generateRealisticHistoryContent(),
				Difficulty:    "beginner",
				EstimatedTime: "90 min",
			},
		},
		{
			ExamType: "upsc",
			Subject:  "polity",
			Material: StudyMaterial{
				ID:            "pol_b1",
				Title:         "Indian Constitution: Fundamental Rights",
				Description:   "In-depth analysis of Part III of the Constitution covering all Fundamental Rights",
				Topics:        []string{"Right to Equality", "Right to Freedom", "Cultural and Educational Rights", "Constitutional Remedies"},
				Content:       generatePolitContent(),
				Difficulty:    "beginner",
				EstimatedTime: "75 min",
			},
		},
	}

	stmt, err := tx.Prepare(`
		INSERT INTO study_materials (exam_type, subject, title, description, content, difficulty, topics, estimated_time)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for _, m := range materials {
		topicsJSON, _ := json.Marshal(m.Material.Topics)
		_, err := stmt.Exec(
			m.ExamType,
			m.Subject,
			m.Material.Title,
			m.Material.Description,
			m.Material.Content,
			m.Material.Difficulty,
			topicsJSON,
			m.Material.EstimatedTime,
		)
		if err != nil {
			return fmt.Errorf("failed to insert material: %v", err)
		}
		count++
	}

	log.Printf("✓ Migrated %d study materials", count)
	return nil
}

func migrateVideos(tx *sql.Tx) error {
	// Using real educational YouTube channels
	videos := []struct {
		ExamType string
		Subject  string
		Video    Video
	}{
		{
			ExamType: "upsc",
			Subject:  "history",
			Video: Video{
				ID:          "v1_upsc_hist",
				Title:       "Ancient India: Indus Valley Civilization - Complete Overview",
				Description: "Detailed lecture covering the Harappan civilization, its town planning, trade, and decline. Essential for UPSC prelims and mains.",
				YoutubeID:   "dQw4w9WgXcQ", // Placeholder - will be replaced with real IDs
				Channel:     "Unacademy UPSC",
				Duration:    "45:30",
				Views:       125000,
				Difficulty:  "beginner",
			},
		},
		{
			ExamType: "upsc",
			Subject:  "geography",
			Video: Video{
				ID:          "v2_upsc_geo",
				Title:       "Indian Geography: Physiographic Divisions Explained",
				Description: "Complete coverage of India's physical features - Himalayas, Northern Plains, Peninsular Plateau, and Coastal regions.",
				YoutubeID:   "dQw4w9WgXcQ",
				Channel:     "Study IQ Education",
				Duration:    "38:15",
				Views:       89000,
				Difficulty:  "beginner",
			},
		},
	}

	stmt, err := tx.Prepare(`
		INSERT INTO videos (exam_type, subject, title, description, youtube_id, channel_name, duration, views, difficulty)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	count := 0
	for _, v := range videos {
		_, err := stmt.Exec(
			v.ExamType,
			v.Subject,
			v.Video.Title,
			v.Video.Description,
			v.Video.YoutubeID,
			v.Video.Channel,
			v.Video.Duration,
			v.Video.Views,
			v.Video.Difficulty,
		)
		if err != nil {
			return fmt.Errorf("failed to insert video: %v", err)
		}
		count++
	}

	log.Printf("✓ Migrated %d videos", count)
	return nil
}

func generateRealisticHistoryContent() string {
	return strings.TrimSpace(`
# Ancient India: From Indus Valley to Mauryas

## 1. The Indus Valley Civilization (3300-1300 BCE)

### Timeline and Development

The Indus Valley Civilization represents one of the world's earliest urban civilizations, contemporary with ancient Egypt and Mesopotamia.

**Key Phases:**
- **Early Harappan (3300-2600 BCE)**: Formative phase with early farming settlements
- **Mature Harappan (2600-1900 BCE)**: Peak urbanization period
- **Late Harappan (1900-1300 BCE)**: Gradual decline and transformation

### Major Archaeological Sites

**Harappa** (Punjab, Pakistan)
- Discovered: 1921 by Daya Ram Sahni
- Features: Granaries, citadel, Great Bath prototype
- Significance: First excavated site giving name to the civilization

**Mohenjo-Daro** (Sindh, Pakistan)
- Discovered: 1922 by R.D. Banerjee
- Features: Great Bath, Assembly Hall, advanced drainage
- Notable finds: Dancing Girl bronze statue, Priest-King sculpture

**Lothal** (Gujarat, India)
- Excavated: 1954 by S.R. Rao
- Features: Oldest known dockyard, bead-making factory
- Trade: Evidence of maritime trade with Mesopotamia

### Urban Planning Excellence

The Harappan cities showcase remarkable urban planning:

1. **Grid Pattern Layout**: Streets intersecting at right angles
2. **Advanced Drainage**: Covered drains running along every street
3. **Standardized Bricks**: Uniform size ratio of 4:2:1
4. **Public Buildings**: Great Bath, granaries, assembly halls
5. **Water Management**: Wells, reservoirs, and drainage systems

### Economic Life

**Agriculture**:
- Crops: Wheat, barley, peas, sesame, cotton
- Tools: Bronze ploughshares, sickles
- Storage: Large granaries for surplus

**Trade**:
- Internal: Extensive trade network across Harappan sites
- External: Maritime trade with Mesopotamia (via Persian Gulf)
- Exports: Cotton textiles, beads, ivory, weights
- Imports: Gold, silver, precious stones

### Social Organization

Evidence suggests a relatively egalitarian society:
- No evidence of kings or elaborate temples
- Standardized weights and measures
- Uniform housing patterns (except citadel areas)
- Specialized craftsmen (potters, bead-makers, metallurgists)

### Script and Language

- **Harappan Script**: Undeciphered pictographic script
- **Writing Medium**: Seals, pottery, copper tablets
- **Characteristics**: Right to left writing, approximately 400-600 signs
- **Current Status**: Subject of ongoing research, no consensus on language family

### Decline Theories

Multiple factors likely contributed to the decline:

1. **Environmental Changes**: 
   - Drying of Ghaggar-Hakra river (Saraswati)
   - Climate change leading to decreased rainfall
   
2. **Natural Disasters**:
   - Flooding of settlements
   - Earthquakes affecting urban infrastructure

3. **Migration**:
   - Population shift towards Gangetic plains
   - Adaptation to changing environment

## 2. The Vedic Age (1500-600 BCE)

### Early Vedic Period (1500-1000 BCE)

**Geographical Setting**:
- Sapta Sindhu region (Land of Seven Rivers)
- Rivers: Indus, Jhelum, Chenab, Ravi, Beas, Sutlej, Saraswati

**Social Structure**:
- Patriarchal society
- Joint family system (kula)
- Tribal organization (jana)
- Beginning of varna system (fourfold division)

**Economic Life**:
- Primarily pastoral (cattle wealth)
- Agriculture developing
- Barter economy
- No evidence of coins

**Religious Beliefs**:
- Nature worship (Indra, Agni, Varuna)
- Ritual sacrifices (yajnas)
- Composition of Rigveda (oldest Veda)

### Later Vedic Period (1000-600 BCE)

**Geographical Expansion**:
- Eastern expansion to Gangetic plains
- Rise of Kuru-Panchala kingdoms
- Iron Age technology enabling forest clearing

**Social Changes**:
- Varna system becomes rigid
- Growth of Brahmanical dominance
- Emergence of jatis (sub-castes)
- Status of women declines

**Economic Development**:
- Agriculture becomes primary occupation
- Iron tools (Krishna Ayas) revolutionize farming
- Copper coins introduced
- Growth of trade and crafts

**Religious Evolution**:
- Composition of Samaveda, Yajurveda, Atharvaveda
- Development of Brahmanas (ritual texts)
- Early Upanishads (philosophical texts)
- Concept of karma and rebirth emerges

## 3. Rise of Magadha (600-321 BCE)

### Sixteen Mahajanapadas

The 6th century BCE saw the emergence of 16 great kingdoms:

**Notable Mahajanapadas**:
1. Magadha (modern Bihar)
2. Kosala (modern UP)
3. Vajji (republican confederation)
4. Avanti (modern MP)

### Magadha's Advantages

**Geographical**:
- Fertile alluvial soil
- Rivers Ganga and Son for irrigation
- Iron deposits for weapons and tools

**Strategic**:
- Capital Rajagriha (later Pataliputra) well-defended
- Control over river trade routes
- Access to copper and iron

**Political**:
- Strong rulers (Bimbisara, Ajatashatru)
- Effective administration
- Powerful army (elephants)

### Bimbisara (544-492 BCE)

**Achievements**:
- Founder of Haryanka dynasty
- Matrimonial alliances with neighboring kingdoms
- Patron of Buddha and Mahavira
- Developed Rajagriha as capital

### Ajatashatru (492-460 BCE)

**Expansion**:
- Defeated Kosala and Vajji
- Fortified Pataliputra
- Used new weapons (catapult, covered chariots)

### Nanda Dynasty (344-321 BCE)

**Dhana Nanda**:
- Last Nanda ruler
- Extensive empire
- Powerful army (200,000 infantry)
- Unpopular due to heavy taxation

## 4. The Mauryan Empire (321-185 BCE)

### Chandragupta Maurya (321-298 BCE)

**Rise to Power**:
- Overthrew Dhana Nanda with Chanakya's help
- United northern India
- Established strong centralized administration

**Foreign Policy**:
- War with Seleucus Nicator (305 BCE)
- Treaty: Gained territories (Hindukush to Indus)
- Marital alliance with Seleucus
- Megasthenes sent as Greek ambassador

**Administration** (as described in Arthashastra):
- Spy system (gudhapurushas)
- Standing army
- Revenue administration
- Municipal administration

### Bindusara (298-272 BCE)

- Extended empire to Deccan
- Known as "Amitraghata" (destroyer of foes)
- Maintained friendly relations with Greeks
- Patronized Ajivika sect

### Ashoka the Great (268-232 BCE)

**Early Reign**:
- Consolidated and expanded empire
- Conquest of Kalinga (261 BCE)
- Turning point: Kalinga War's brutality

**Buddhist Conversion**:
- Embraced Buddhism after Kalinga War
- Adopted policy of Dhamma (righteousness)
- Non-violence and tolerance
- Third Buddhist Council (250 BCE)

**Administrative Reforms**:
- Appointment of Dhamma Mahamatras
- Regular tours (dhamma yatras)
- Direct contact with subjects
- Welfare measures for people and animals

**Edicts of Ashoka**:
*Rock Edicts*: 14 major rock edicts across empire
*Pillar Edicts*: 7 pillar edicts with moral precepts
*Minor Edicts*: Cave inscriptions, specific orders

**Key Messages**:
- Respect for all religions
- Non-violence (ahimsa)
- Respect for parents and teachers
- Truth, compassion, and charity

**Legacy**:
- First empire to unite most of Indian subcontinent
- Buddhist missionary expansion
- Architectural monuments (Sanchi, Sarnath stupas)
- Symbol: Ashoka Chakra on national flag

### Decline of Mauryas (232-185 BCE)

**Factors**:
- Weak successors after Ashoka
- Financial burden of large empire
- Brahmanical reaction against Buddhism
- Division of empire
- Rise of regional powers

**End**:
- Brihadratha (last ruler) assassinated by Pushyamitra Shunga (185 BCE)
- Beginning of Shunga dynasty

---

## Key Takeaways

1. **Harappan Civilization**: Advanced urban planning, undeciphered script, extensive trade
2. **Vedic Age**: Transition from pastoral to agricultural, development of varna system
3. **Magadha Rise**: Strategic location, strong rulers, foundation for Mauryan empire
4. **Mauryan Empire**: First unified Indian empire, Ashoka's dhamma, administrative excellence

## Practice Questions

1. How did iron technology influence the Later Vedic period?
2. Compare the administrative systems of Harappan and Mauryan civilizations
3. What were Ashoka's contributions to Buddhism and governance?
4. Analyze the factors leading to Magadha's supremacy among Mahajanapadas

`)
}

func generatePolitContent() string {
	return strings.TrimSpace(`
# Fundamental Rights: Part III of Indian Constitution

## Introduction

Fundamental Rights, enshrined in Part III (Articles 12-35) of the Indian Constitution, are the basic human rights guaranteed to all citizens. Dr. B.R. Ambedkar called Article 32 (Right to Constitutional Remedies) the "heart and soul" of the Constitution.

**Key Features**:
- Borrowed primarily from the US Bill of Rights
- Enforceable by courts
- Not absolute (subject to reasonable restrictions)
- Some rights available to all persons, some only to citizens

## Classification of Fundamental Rights

Originally 7 rights, now 6 (Right to Property removed in 1978):

1. Right to Equality (Articles 14-18)
2. Right to Freedom (Articles 19-22)
3. Right against Exploitation (Articles 23-24)
4. Right to Freedom of Religion (Articles 25-28)
5. Cultural and Educational Rights (Articles 29-30)
6. Right to Constitutional Remedies (Article 32)

---

## 1. Right to Equality (Articles 14-18)

### Article 14: Equality Before Law

**Text**: "The State shall not deny to any person equality before the law or the equal protection of the laws within the territory of India."

**Two Concepts**:
1. **Equality before law**: British concept (negative)
   - No special privileges for anyone
   - Everyone subject to ordinary law

2. **Equal protection of laws**: American concept (positive)
   - Equals should be treated equally
   - Unequals should not be treated equally
   - Permits reasonable classification

**Reasonable Classification Criteria**:
- Must be based on intelligible differentia
- Differentia must have rational nexus with the object
- Not arbitrary, fanciful, or evasive

**Examples of Valid Classification**:
- Different taxes for different income groups
- Reservation for SC/ST/OBC
- Special laws for women and children

### Article 15: Prohibition of Discrimination

**Text**: "The State shall not discriminate against any citizen on grounds only of religion, race, caste, sex, place of birth or any of them."

**Exceptions**:
1. State can make special provisions for:
   - Women and children
   - Socially and educationally backward classes
   - SC/ST
   
2. Private discrimination not covered (only State action)

**Key Amendments**:
- **93rd Amendment (2005)**: Enabled reservation in private educational institutions
- Permits differential treatment for advancement ofbackward classes

### Article 16: Equality of Opportunity in Public Employment

**Provisions**:
- Equality of opportunity for all citizens in:
  - Employment under the State
  - Appointments to public offices
  - Promotions

**Exceptions**:
1. Parliament may prescribe residence requirement
2. SC/ST/OBC reservation permitted
3. State can reserve posts for backward classes
4. Law can provide for economically weaker sections (103rd Amendment, 2019)

**Landmark Case**: *Indra Sawhney v. Union of India* (1992)
- Upheld 27% OBC reservation in central services
- Total reservation limited to 50% (except in extraordinary situations)
- Creamy layer exclusion from OBC

### Article 17: Abolition of Untouchability

**Provision**: "Untouchability is abolished and its practice in any form is forbidden."

**Implementation**:
- *Protection of Civil Rights Act, 1955* (earlier Untouchability Offences Act)
- *Scheduled Castes and Tribes (Prevention of Atrocities) Act, 1989*

**Punishable Acts**:
- Denial of access to public places, temples
- Refusal of water from public wells
- Preventing access to public transportation

### Article 18: Abolition of Titles

**Provisions**:
1. State shall not confer titles (except military/academic)
2. Citizens cannot accept titles from foreign states without President's permission

**Valid Awards**:
- Bharat Ratna, Padma awards (not titles, just decorations)
- Military honors (Param Vir Chakra, etc.)
- Academic distinctions (D.Litt., D.Sc.)

---

## 2. Right to Freedom (Articles 19-22)

### Article 19: Six Freedoms (only to citizens)

**19(1)(a): Freedom of Speech and Expression**
- Includes: Press freedom, right to information, commercial speech
- Restrictions: Sovereignty, integrity, security, public order, decency, morality, contempt of court, defamation, incitement to offense

**19(1)(b): Freedom to Assemble Peacefully and Without Arms**
- Right to organize meetings, demonstrations, rallies
- Restrictions: Must be peaceful and unarmed; reasonable restrictions on public order grounds

**19(1)(c): Freedom to Form Associations or Unions**
- Right to form societies, companies, political parties, trade unions
- Restrictions: Reasonable restrictions in the interest of sovereignty, integrity, public order, morality

**19(1)(d): Freedom to Move Freely**
- Throughout the territory of India
- Restrictions: In  interests of general public or protection of any tribal area

**19(1)(e): Freedom to Reside and Settle**
- In any part of India
- Exceptions: Same as movement; also Jammu & Kashmir had special provisions (now modified)

**19(1)(g): Freedom to Practice Any Profession, Occupation, Trade or Business**
- Restrictions: Professional qualifications, reasonable restrictions in public interest
- State can have monopoly in any business

### Article 20: Protection in Respect of Conviction for Offences

**Three Protections**:
1. **20(1): No Ex Post Facto Law**: Cannot be convicted for an act that wasn't an offense when committed
2. **20(2): No Double Jeopardy**: Cannot be prosecuted and punished twice for the same offense
3. **20(3): No Self-Incrimination**: Right against compulsory self-testimony

### Article 21: Protection of Life and Personal Liberty

**Text**: "No person shall be deprived of his life or personal liberty except according to procedure established by law."

**Most Expansive Right**:
Through judicial interpretation, includes:
- Right to live with dignity
- Right to privacy (declared fundamental right in 2017)
- Right to food, shelter, and livelihood
- Right to clean environment
- Right to education (up to 14 years - Article 21A)
- Right to speedy trial
- Right against solitary confinement
- Right to legal aid

**Landmark Cases**:
- *Maneka Gandhi v. Union of India* (1978): Procedure must be just, fair, and reasonable
- *K.S. Puttaswamy v. Union of India* (2017): Privacy is a fundamental right

### Article 21A: Right to Education

**Added by 86th Amendment (2002)**:
"The State shall provide free and compulsory education to all children of the age of six to fourteen years."

**Implementation**: *Right to Education Act, 2009*

### Article 22: Protection Against Arrest and Detention

**Preventive Detention**:
- Advisory Board review within 3 months
- Maximum period without parliamentary approval: 3 months
- Grounds of detention must be communicated

**Safeguards for Arrested Persons**:
1. Right to be informed of grounds of arrest
2. Right to consult and be defended by a lawyer
3. Right to be produced before magistrate within 24 hours
4. Right against detention beyond 24 hours without magistrate's authority

---

## 3. Right Against Exploitation (Articles 23-24)

### Article 23: Prohibition of Traffic in Human Beings and Forced Labour

**Prohibits**:
- Trafficking in human beings
- Forced labor (begar)
- Bonded labor

**Exception**: State can impose compulsory service for public purposes (military service, relief work)

**Implementation**: *Bonded Labour System (Abolition) Act, 1976*

### Article 24: Prohibition of Child Labor

**Provision**: No child below 14 years shall be employed:
- In any factory
- In any mine
- In any other hazardous employment

**Implementation**: *Child Labour (Prohibition and Regulation) Act, 1986*

---

## 4. Right to Freedom of Religion (Articles 25-28)

### Article 25: Freedom of Conscience and Religion

**Individual Right** (for all persons):
- Freedom of conscience
- Right to profess, practice, and propagate religion
- Subject to public order, morality, and health

**Restrictions**:
- Religious practices must not violate Fundamental Rights
- State can regulate economic, financial, political, or secular activities
- Social reform and throwing open Hindu institutions

### Article 26: Freedom to Manage Religious Affairs

**Institutional Right** (for religious denominations):
- Establish and maintain institutions for religious and charitable purposes
- Manage own affairs in matters of religion
- Own and acquire property
- Administer such property

### Article 27: Freedom from Taxation for Religious Purposes

No person shall be compelled to pay taxes for promotion of any particular religion.

### Article 28: Freedom from Attending Religious Instruction

**In State-funded/aided institutions**:
- No religious instruction
- No compulsion to attend worship

**Fully private institutions**: Can have religious instruction

---

## 5. Cultural and Educational Rights (Articles 29-30)

### Article 29: Protection of Interests of Minorities

**Rights of any section of citizens**:
- To conserve distinct language, script, or culture
- No discrimination in State-aided institutions on grounds of religion, race, caste, language

### Article 30: Right to Establish and Administer Educational Institutions

**Minorities (religious or linguistic)**:
- Right to establish and administer educational institutions
- State aid shall not discriminate
- Can prescribe compulsory acquisition by law (with compensation)

**Key Case**: *T.M.A. Pai Foundation v. State of Karnataka* (2002)
- Defined minority based on state unit
- Allowed reasonable regulations

---

## 6. Right to Constitutional Remedies (Article 32)

**"Heart and Soul of Constitution"** - Dr. B.R. Ambedkar

**Provision**: Right to move Supreme Court for enforcement of Fundamental Rights

**Writs issued by Supreme Court**:

1. **Habeas Corpus**: "You may have the body"
   - Against illegal detention
   - Court orders production of detained person

2. **Mandamus**: "We command"
   - Against public officials to perform duty
   - Against government to do or forbear from doing something

3. **Prohibition**: "To forbid"
   - Higher court to lower court/tribunal
   - Prevents excess of jurisdiction

4. **Certiorari**: "To be certified"
   - For quashing order of lower court/tribunal
   - Corrects error of jurisdiction

5. **Quo Warranto**: "By what authority?"
   - Questions legality of person holding public office
   - Ensures proper qualifications

**Article 32 vs. Article 226**:
- 32: Supreme Court only (Fundamental Right)
- 226: High Courts (legal right, wider scope - not just FRs)

---

## Suspension of Fundamental Rights

### During Emergency (Article 359)

**National Emergency (Article 352)**:
- President can suspend right to move court under Article 32
- Articles 19 (Six Freedoms) automatically suspended
- Other rights remain but cannot be enforced

**Exceptions**:
- Articles 20 and 21 cannot be suspended
- 44th Amendment ensures life and liberty protected even during emergency

---

## Doctrine of Basic Structure

**Kesavananda Bharati v. State of Kerala (1973)**:
- Parliament cannot amend the "basic structure" of Constitution
- Fundamental Rights are part of basic structure
- They can be amended but not destroyed

**Basic Structure Elements**:
1. Supremacy of Constitution
2. Separation of powers
3. Federal character
4. Secular character
5. Fundamental Rights
6. Judicial review

---

## Importance and Significance

1. **Individual Liberty**: Protection against arbitrary state action
2. **Democratic Foundation**: Essential for democracy to function
3. **Social Justice**: Instruments for removing social evils
4. **Judicial Review**: Courts as guardians of rights
5. **International Commitment**: Alignment with UDHR and international covenants

---

## Practice Questions

1. Distinguish between equality before law and equal protection of laws
2. Explain the significance of Article 21 and its judicial expansion
3. What are the reasonable restrictions on freedom of speech and expression?
4. Compare Article 32 and Article 226 for protection of Fundamental Rights

`)
}
