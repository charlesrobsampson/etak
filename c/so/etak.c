#include "etak.h"

// -- Variables and constants --

// ── Grid constants ────────────────────────────────────────────────────────────
const so_int etak_DictSize = 3000;
const so_int etak_TotalWords = 4;
const so_int etak_LatDivs = 7976042;
const so_int etak_LonDivsEq = 15952084;
const int64_t etak_TotalCombos = (int64_t)(81000000000000);
const int64_t etak_ShufflePrime = (int64_t)(1711123301);
const int64_t etak_ShuffleInv = (int64_t)(47481854766701);

// gridFactor = LonDivsEq * LatDivs / π — used by rowStart() for O(1) lookup.
static const double gridFactor = (double)(etak_LonDivsEq) * (double)(etak_LatDivs) / math_Pi;

// earthRadiusM is the mean Earth radius in metres.
static const double earthRadiusM = 6371000.0;

// ── Address length ────────────────────────────────────────────────────────────
// AddrLen is the maximum length of an encoded address including null terminator.
// Worst case: 7+1+7+1+7+1+7 = 31 chars + '\0' = 32 bytes.
const so_int etak_AddrLen = 32;

// errors.go defines the sentinel errors for the etak So module.
//
// So only supports package-level sentinel errors created with errors.New.
// Dynamic errors (fmt.Errorf, errors wrapping) are not supported.
// Errors are compared with == (pointer equality, O(1)).
so_Error etak_ErrLatOutOfRange = errors_New(so_str("etak: latitude must be in [-90, 90]"));
so_Error etak_ErrLonOutOfRange = errors_New(so_str("etak: longitude must be in [-180, 180]"));
so_Error etak_ErrWrongWordCount = errors_New(so_str("etak: address must contain exactly 4 words"));
so_Error etak_ErrUnknownWord = errors_New(so_str("etak: unknown word in address"));
so_Error etak_ErrBearingOutOfRange = errors_New(so_str("etak: bearing must be in [0, 360]"));
so_Error etak_ErrInterpolateCount = errors_New(so_str("etak: Interpolate requires n >= 2"));
so_Error etak_ErrInvalidPlusCode = errors_New(so_str("etak: invalid Plus Code"));
so_Error etak_ErrUTMOutOfRange = errors_New(so_str("etak: UTM undefined beyond +/-84 degrees latitude"));
so_Error etak_ErrUTMParse = errors_New(so_str("etak: cannot parse UTM string"));
so_Error etak_ErrUnknownUnit = errors_New(so_str("etak: unknown distance unit"));

// Direction constants.
const double etak_North = 0.0;
const double etak_NorthEast = 45.0;
const double etak_East = 90.0;
const double etak_SouthEast = 135.0;
const double etak_South = 180.0;
const double etak_SouthWest = 225.0;
const double etak_West = 270.0;
const double etak_NorthWest = 315.0;
const etak_NeighborDirection etak_DirN = 0;
const etak_NeighborDirection etak_DirNE = 1;
const etak_NeighborDirection etak_DirE = 2;
const etak_NeighborDirection etak_DirSE = 3;
const etak_NeighborDirection etak_DirS = 4;
const etak_NeighborDirection etak_DirSW = 5;
const etak_NeighborDirection etak_DirW = 6;
const etak_NeighborDirection etak_DirNW = 7;

// Plus Code (Open Location Code) support.
// strings.ReplaceAll is not in So — replaced with a manual byte scan.
static const so_String olcAlphabet = so_str("23456789CFGHJMPQRVWX");
static const so_int olcBase = 20;
static double olcPairResolutions[5] = {20.0, 1.0, 0.05, 0.0025, 0.000125};

// WGS84 ellipsoid constants.
static const double wgs84A = 6378137.0;
static const double wgs84F = 1.0 / 298.257223563;
static const double wgs84E2 = 2 * wgs84F - wgs84F * wgs84F;
static const double wgs84EP2 = wgs84E2 / (1 - wgs84E2);
static const double utmK0 = 0.9996;
static const double utmE0 = 500000.0;
static const double utmN0S = 10000000.0;

// words is the dictionary used for encoding and decoding.
// Position in this array is the word's index in the base-3000 encoding.
// Order is fixed — do not reorder. Generated from etak-words/words.txt.
static so_String words[3000] = {so_str("aback"), so_str("abide"), so_str("able"), so_str("abler"), so_str("abloom"), so_str("abode"), so_str("above"), so_str("abraded"), so_str("absence"), so_str("absent"), so_str("absorb"), so_str("abyss"), so_str("accrue"), so_str("accrued"), so_str("ache"), so_str("aching"), so_str("acid"), so_str("acidic"), so_str("acidy"), so_str("acne"), so_str("acorn"), so_str("acre"), so_str("active"), so_str("actual"), so_str("acumen"), so_str("adage"), so_str("adept"), so_str("adhere"), so_str("adjust"), so_str("ado"), so_str("adobe"), so_str("adorn"), so_str("adrift"), so_str("adroit"), so_str("adult"), so_str("advent"), so_str("aegis"), so_str("aerial"), so_str("afford"), so_str("afoot"), so_str("agate"), so_str("agave"), so_str("aged"), so_str("agent"), so_str("agile"), so_str("aglow"), so_str("agreed"), so_str("ahoy"), so_str("alarum"), so_str("albeit"), so_str("alcove"), so_str("alcoves"), so_str("alder"), so_str("alga"), so_str("algae"), so_str("alien"), so_str("alight"), so_str("aligned"), so_str("alive"), so_str("allay"), so_str("allied"), so_str("allot"), so_str("allow"), so_str("allure"), so_str("allured"), so_str("aloft"), so_str("alone"), so_str("aloof"), so_str("aloud"), so_str("alpine"), so_str("altar"), so_str("alter"), so_str("altered"), so_str("amaze"), so_str("amazon"), so_str("amber"), so_str("ambered"), so_str("ambush"), so_str("amended"), so_str("amid"), so_str("amino"), so_str("amiss"), so_str("amp"), so_str("anchor"), so_str("ancient"), so_str("anew"), so_str("angel"), so_str("angelic"), so_str("angular"), so_str("animal"), so_str("ankle"), so_str("annex"), so_str("annoy"), so_str("anode"), so_str("ant"), so_str("antenna"), so_str("antic"), so_str("antler"), so_str("anvil"), so_str("anxious"), so_str("apart"), so_str("aphid"), so_str("apple"), so_str("apricot"), so_str("apron"), so_str("arbor"), so_str("arc"), so_str("arcade"), so_str("arcane"), so_str("arch"), so_str("archaic"), so_str("archway"), so_str("ardent"), so_str("ardour"), so_str("arduous"), so_str("area"), so_str("arena"), so_str("argon"), so_str("arise"), so_str("ark"), so_str("arm"), so_str("armored"), so_str("army"), so_str("aroma"), so_str("arrayed"), so_str("arson"), so_str("artful"), so_str("article"), so_str("artsy"), so_str("ascot"), so_str("ash"), so_str("ashen"), so_str("ashore"), so_str("ashy"), so_str("aside"), so_str("aspen"), so_str("asphalt"), so_str("astral"), so_str("astute"), so_str("asunder"), so_str("atlas"), so_str("atoll"), so_str("atom"), so_str("atone"), so_str("attic"), so_str("attract"), so_str("auburn"), so_str("audible"), so_str("auditor"), so_str("augur"), so_str("author"), so_str("autumn"), so_str("avail"), so_str("avert"), so_str("avian"), so_str("avid"), so_str("avow"), so_str("awake"), so_str("awash"), so_str("awed"), so_str("awfully"), so_str("awn"), so_str("awry"), so_str("axe"), so_str("axl"), so_str("azure"), so_str("back"), so_str("badger"), so_str("baffled"), so_str("bag"), so_str("bagel"), so_str("bait"), so_str("balance"), so_str("bald"), so_str("bale"), so_str("ball"), so_str("balmy"), so_str("banal"), so_str("banana"), so_str("band"), so_str("bandit"), so_str("bane"), so_str("bangs"), so_str("banjo"), so_str("banter"), so_str("bap"), so_str("bare"), so_str("bark"), so_str("barley"), so_str("barn"), so_str("barren"), so_str("basalt"), so_str("base"), so_str("bashful"), so_str("basic"), so_str("basil"), so_str("basin"), so_str("basket"), so_str("baste"), so_str("bat"), so_str("batch"), so_str("bath"), so_str("bathing"), so_str("battle"), so_str("batty"), so_str("bay"), so_str("bayonet"), so_str("beach"), so_str("bead"), so_str("beak"), so_str("beaker"), so_str("beam"), so_str("beamy"), so_str("bean"), so_str("beat"), so_str("beaver"), so_str("beckon"), so_str("bed"), so_str("bedewed"), so_str("bedlam"), so_str("bedrock"), so_str("bee"), so_str("beech"), so_str("beef"), so_str("beet"), so_str("beetle"), so_str("befall"), so_str("beguile"), so_str("beige"), so_str("bell"), so_str("bellow"), so_str("bellows"), so_str("below"), so_str("belt"), so_str("belted"), so_str("bemused"), so_str("benched"), so_str("bend"), so_str("beneath"), so_str("benign"), so_str("bereft"), so_str("berry"), so_str("berth"), so_str("bestow"), so_str("bey"), so_str("bib"), so_str("biceps"), so_str("bid"), so_str("billow"), so_str("bin"), so_str("bine"), so_str("biome"), so_str("birch"), so_str("bird"), so_str("birdy"), so_str("bison"), so_str("bite"), so_str("bitter"), so_str("blab"), so_str("black"), so_str("blade"), so_str("blanch"), so_str("bland"), so_str("blank"), so_str("blast"), so_str("blaze"), so_str("bleak"), so_str("bleary"), so_str("bleed"), so_str("blend"), so_str("blessed"), so_str("blight"), so_str("blink"), so_str("blithe"), so_str("bloat"), so_str("bloated"), so_str("blob"), so_str("block"), so_str("bloke"), so_str("blood"), so_str("bloom"), so_str("blossom"), so_str("blot"), so_str("blue"), so_str("bluff"), so_str("blunt"), so_str("blur"), so_str("blurt"), so_str("board"), so_str("boat"), so_str("bobbin"), so_str("body"), so_str("bog"), so_str("boggy"), so_str("bold"), so_str("bolt"), so_str("bolted"), so_str("bolting"), so_str("bond"), so_str("bonded"), so_str("bone"), so_str("boney"), so_str("book"), so_str("boon"), so_str("boor"), so_str("boot"), so_str("bop"), so_str("boss"), so_str("botch"), so_str("bough"), so_str("boulder"), so_str("bouncy"), so_str("bounty"), so_str("bow"), so_str("bowl"), so_str("box"), so_str("boxer"), so_str("brace"), so_str("braid"), so_str("bran"), so_str("branch"), so_str("brash"), so_str("brassy"), so_str("brave"), so_str("brawny"), so_str("break"), so_str("bream"), so_str("breech"), so_str("breeze"), so_str("breezy"), so_str("brew"), so_str("bridge"), so_str("bridged"), so_str("bridle"), so_str("brief"), so_str("bright"), so_str("brim"), so_str("brimful"), so_str("brink"), so_str("briny"), so_str("brisk"), so_str("bristle"), so_str("brittle"), so_str("broad"), so_str("broken"), so_str("bronze"), so_str("brooch"), so_str("brood"), so_str("brooded"), so_str("brook"), so_str("broom"), so_str("brother"), so_str("brown"), so_str("brunt"), so_str("brush"), so_str("brutal"), so_str("bub"), so_str("bubble"), so_str("bucket"), so_str("bud"), so_str("buff"), so_str("bug"), so_str("bugle"), so_str("bulb"), so_str("bulge"), so_str("bulging"), so_str("bulk"), so_str("bumble"), so_str("bumpy"), so_str("bunch"), so_str("bundle"), so_str("buoy"), so_str("burly"), so_str("burner"), so_str("burrow"), so_str("burst"), so_str("bush"), so_str("button"), so_str("byre"), so_str("cabal"), so_str("cabinet"), so_str("cactus"), so_str("cage"), so_str("cagey"), so_str("cairn"), so_str("cake"), so_str("calf"), so_str("calico"), so_str("callous"), so_str("calm"), so_str("calming"), so_str("camel"), so_str("camp"), so_str("camping"), so_str("canal"), so_str("candid"), so_str("candy"), so_str("cane"), so_str("canny"), so_str("canoe"), so_str("canopy"), so_str("cant"), so_str("canter"), so_str("canvas"), so_str("canyon"), so_str("cap"), so_str("capable"), so_str("cape"), so_str("captain"), so_str("captive"), so_str("capture"), so_str("car"), so_str("carb"), so_str("card"), so_str("careful"), so_str("cargo"), so_str("carol"), so_str("carp"), so_str("carrot"), so_str("cart"), so_str("carve"), so_str("cascade"), so_str("casket"), so_str("cast"), so_str("castle"), so_str("cat"), so_str("cattail"), so_str("catty"), so_str("cave"), so_str("caveat"), so_str("cavern"), so_str("caverns"), so_str("cavort"), so_str("caw"), so_str("cedar"), so_str("celery"), so_str("cellar"), so_str("cello"), so_str("cement"), so_str("century"), so_str("ceramic"), so_str("chaff"), so_str("chalice"), so_str("chalk"), so_str("chalky"), so_str("chamber"), so_str("channel"), so_str("chant"), so_str("chaotic"), so_str("chap"), so_str("char"), so_str("charm"), so_str("chary"), so_str("chase"), so_str("chasm"), so_str("chat"), so_str("cheek"), so_str("cherry"), so_str("chess"), so_str("chest"), so_str("chew"), so_str("chewy"), so_str("chi"), so_str("chick"), so_str("child"), so_str("chime"), so_str("chimney"), so_str("chimp"), so_str("chin"), so_str("chip"), so_str("chirpy"), so_str("chisel"), so_str("chomp"), so_str("choosy"), so_str("chop"), so_str("chops"), so_str("chow"), so_str("chrome"), so_str("chub"), so_str("chubby"), so_str("chug"), so_str("chunk"), so_str("cider"), so_str("cinder"), so_str("cipher"), so_str("citrus"), so_str("civic"), so_str("civil"), so_str("clam"), so_str("clamor"), so_str("clamp"), so_str("clamped"), so_str("clang"), so_str("clap"), so_str("clasp"), so_str("clasped"), so_str("classy"), so_str("claw"), so_str("clay"), so_str("clean"), so_str("clear"), so_str("cleft"), so_str("clench"), so_str("clever"), so_str("cliff"), so_str("climate"), so_str("climb"), so_str("climbed"), so_str("clinch"), so_str("cling"), so_str("clingy"), so_str("clip"), so_str("cloak"), so_str("cloaked"), so_str("clock"), so_str("clod"), so_str("clog"), so_str("clone"), so_str("clop"), so_str("close"), so_str("clot"), so_str("cloth"), so_str("clotted"), so_str("cloud"), so_str("cloudy"), so_str("clout"), so_str("clover"), so_str("club"), so_str("clue"), so_str("clump"), so_str("clumsy"), so_str("cluster"), so_str("clutch"), so_str("coal"), so_str("coarse"), so_str("coast"), so_str("coastal"), so_str("coat"), so_str("coax"), so_str("cob"), so_str("cobalt"), so_str("cobble"), so_str("cobra"), so_str("cod"), so_str("cog"), so_str("cohered"), so_str("coif"), so_str("coil"), so_str("coin"), so_str("cola"), so_str("cold"), so_str("cole"), so_str("collect"), so_str("colored"), so_str("colt"), so_str("column"), so_str("coma"), so_str("comb"), so_str("combing"), so_str("comet"), so_str("comfort"), so_str("compass"), so_str("complex"), so_str("conal"), so_str("conch"), so_str("cone"), so_str("coned"), so_str("conga"), so_str("contend"), so_str("contour"), so_str("cook"), so_str("cooked"), so_str("cool"), so_str("cooled"), so_str("cooling"), so_str("coop"), so_str("cop"), so_str("copious"), so_str("copper"), so_str("coral"), so_str("cord"), so_str("cordial"), so_str("cork"), so_str("corn"), so_str("cornet"), so_str("corral"), so_str("correct"), so_str("cosmos"), so_str("costly"), so_str("cot"), so_str("cotton"), so_str("couch"), so_str("cougar"), so_str("cough"), so_str("coup"), so_str("courage"), so_str("court"), so_str("cover"), so_str("covered"), so_str("cow"), so_str("cowl"), so_str("coy"), so_str("crab"), so_str("craft"), so_str("crafty"), so_str("crag"), so_str("craggy"), so_str("crane"), so_str("cranky"), so_str("cranny"), so_str("crazed"), so_str("creak"), so_str("cream"), so_str("creamy"), so_str("creed"), so_str("creek"), so_str("crest"), so_str("crevice"), so_str("crew"), so_str("crib"), so_str("cricket"), so_str("crimson"), so_str("crisp"), so_str("crocus"), so_str("crook"), so_str("crop"), so_str("cross"), so_str("crow"), so_str("crowd"), so_str("crown"), so_str("crucial"), so_str("crude"), so_str("crumb"), so_str("crush"), so_str("crushed"), so_str("crust"), so_str("crusty"), so_str("crux"), so_str("crypt"), so_str("crystal"), so_str("cub"), so_str("cubby"), so_str("cuckoo"), so_str("cup"), so_str("curd"), so_str("cure"), so_str("curl"), so_str("current"), so_str("curvy"), so_str("cushion"), so_str("custom"), so_str("cutesy"), so_str("cyclone"), so_str("cypress"), so_str("dab"), so_str("daffy"), so_str("dagger"), so_str("dais"), so_str("daisy"), so_str("dale"), so_str("dally"), so_str("damage"), so_str("damp"), so_str("dance"), so_str("danger"), so_str("dank"), so_str("dapper"), so_str("dapple"), so_str("dappled"), so_str("daring"), so_str("dark"), so_str("darken"), so_str("darling"), so_str("darn"), so_str("dart"), so_str("dash"), so_str("dashed"), so_str("daub"), so_str("dawn"), so_str("daze"), so_str("dazzled"), so_str("debris"), so_str("decayed"), so_str("decent"), so_str("decided"), so_str("deck"), so_str("decline"), so_str("decor"), so_str("decoy"), so_str("deep"), so_str("deer"), so_str("defense"), so_str("defer"), so_str("deflect"), so_str("deft"), so_str("dell"), so_str("delta"), so_str("deluge"), so_str("den"), so_str("denim"), so_str("dense"), so_str("dent"), so_str("depot"), so_str("depth"), so_str("derby"), so_str("descent"), so_str("desert"), so_str("desk"), so_str("detail"), so_str("device"), so_str("devoted"), so_str("devout"), so_str("dew"), so_str("dewdrop"), so_str("dial"), so_str("diamond"), so_str("digger"), so_str("digit"), so_str("digital"), so_str("dill"), so_str("dim"), so_str("dime"), so_str("dimmed"), so_str("dimple"), so_str("dingo"), so_str("dingy"), so_str("dint"), so_str("dip"), so_str("dipping"), so_str("dirt"), so_str("dirty"), so_str("dish"), so_str("disk"), so_str("dismal"), so_str("display"), so_str("distant"), so_str("ditch"), so_str("ditty"), so_str("dive"), so_str("diverge"), so_str("diverse"), so_str("divot"), so_str("dizzy"), so_str("dob"), so_str("dock"), so_str("dod"), so_str("dodge"), so_str("dodgy"), so_str("dog"), so_str("dolphin"), so_str("dome"), so_str("donkey"), so_str("dons"), so_str("door"), so_str("dormant"), so_str("dose"), so_str("dot"), so_str("dote"), so_str("double"), so_str("dour"), so_str("dove"), so_str("dowdy"), so_str("dowel"), so_str("downy"), so_str("drab"), so_str("draft"), so_str("dragon"), so_str("drain"), so_str("drama"), so_str("drape"), so_str("draw"), so_str("dreamy"), so_str("dreary"), so_str("dredged"), so_str("drench"), so_str("dried"), so_str("drift"), so_str("drink"), so_str("drip"), so_str("dripped"), so_str("drive"), so_str("driven"), so_str("droll"), so_str("drone"), so_str("drool"), so_str("drop"), so_str("drought"), so_str("drown"), so_str("drowsy"), so_str("drum"), so_str("dry"), so_str("dub"), so_str("duck"), so_str("ducky"), so_str("duel"), so_str("duff"), so_str("dull"), so_str("dump"), so_str("dumpy"), so_str("dune"), so_str("dup"), so_str("dupe"), so_str("durable"), so_str("dusk"), so_str("dusky"), so_str("dust"), so_str("dusty"), so_str("duvet"), so_str("dwarf"), so_str("dynamic"), so_str("eager"), so_str("eagle"), so_str("earl"), so_str("early"), so_str("earnest"), so_str("earth"), so_str("earthy"), so_str("ease"), so_str("ebb"), so_str("ebony"), so_str("edge"), so_str("editor"), so_str("eel"), so_str("eerie"), so_str("egg"), so_str("ego"), so_str("egret"), so_str("eider"), so_str("elbow"), so_str("eld"), so_str("eldest"), so_str("elegant"), so_str("element"), so_str("elfin"), so_str("elite"), so_str("elk"), so_str("elm"), so_str("elope"), so_str("else"), so_str("elude"), so_str("emanate"), so_str("embank"), so_str("embark"), so_str("embed"), so_str("ember"), so_str("emcee"), so_str("emery"), so_str("emir"), so_str("emote"), so_str("empire"), so_str("empower"), so_str("empty"), so_str("emu"), so_str("encased"), so_str("endemic"), so_str("endowed"), so_str("endure"), so_str("engulf"), so_str("enlarge"), so_str("entire"), so_str("entrust"), so_str("envious"), so_str("envoy"), so_str("envy"), so_str("eon"), so_str("epic"), so_str("era"), so_str("erupt"), so_str("escape"), so_str("esteem"), so_str("estuary"), so_str("etch"), so_str("eternal"), so_str("evade"), so_str("eve"), so_str("evening"), so_str("evident"), so_str("evoke"), so_str("evolved"), so_str("ewe"), so_str("exhaled"), so_str("exhaust"), so_str("expand"), so_str("expo"), so_str("extend"), so_str("extreme"), so_str("exude"), so_str("eyelid"), so_str("fable"), so_str("fabled"), so_str("facet"), so_str("factor"), so_str("fad"), so_str("faint"), so_str("faith"), so_str("falcon"), so_str("fallow"), so_str("false"), so_str("famine"), so_str("fan"), so_str("fancy"), so_str("farmer"), so_str("fast"), so_str("fat"), so_str("father"), so_str("fathom"), so_str("fawn"), so_str("fax"), so_str("feast"), so_str("feather"), so_str("feisty"), so_str("feline"), so_str("felon"), so_str("felt"), so_str("femur"), so_str("fend"), so_str("fennel"), so_str("fern"), so_str("ferret"), so_str("ferry"), so_str("fervid"), so_str("fetch"), so_str("fetter"), so_str("feud"), so_str("fever"), so_str("fey"), so_str("fib"), so_str("fiber"), so_str("fibula"), so_str("fief"), so_str("field"), so_str("fierce"), so_str("fiery"), so_str("fifty"), so_str("fig"), so_str("file"), so_str("fill"), so_str("film"), so_str("filmy"), so_str("filter"), so_str("fin"), so_str("finch"), so_str("finger"), so_str("fink"), so_str("fire"), so_str("fish"), so_str("fishy"), so_str("fist"), so_str("fit"), so_str("fixed"), so_str("fixing"), so_str("fixture"), so_str("fizzy"), so_str("fjord"), so_str("flag"), so_str("flail"), so_str("flak"), so_str("flaky"), so_str("flaming"), so_str("flank"), so_str("flanked"), so_str("flare"), so_str("flared"), so_str("flashy"), so_str("flask"), so_str("flat"), so_str("flatten"), so_str("flaw"), so_str("flawy"), so_str("flea"), so_str("fledge"), so_str("fleece"), so_str("flesh"), so_str("flex"), so_str("flick"), so_str("flinch"), so_str("fling"), so_str("flint"), so_str("flinty"), so_str("flip"), so_str("flit"), so_str("float"), so_str("flocked"), so_str("flood"), so_str("floor"), so_str("flop"), so_str("floppy"), so_str("flora"), so_str("floret"), so_str("flow"), so_str("flower"), so_str("flowing"), so_str("fluent"), so_str("fluff"), so_str("fluffy"), so_str("fluid"), so_str("fluke"), so_str("fluky"), so_str("flume"), so_str("flunk"), so_str("flute"), so_str("flutter"), so_str("flux"), so_str("fly"), so_str("foam"), so_str("foaming"), so_str("foamy"), so_str("focused"), so_str("foe"), so_str("fog"), so_str("fogged"), so_str("foggy"), so_str("fogy"), so_str("foil"), so_str("fold"), so_str("folksy"), so_str("folly"), so_str("fond"), so_str("fonder"), so_str("font"), so_str("food"), so_str("foot"), so_str("footed"), so_str("foray"), so_str("force"), so_str("ford"), so_str("foreign"), so_str("forest"), so_str("forge"), so_str("forged"), so_str("fork"), so_str("formal"), so_str("fort"), so_str("forte"), so_str("fox"), so_str("foxy"), so_str("frail"), so_str("frame"), so_str("framed"), so_str("frank"), so_str("fray"), so_str("free"), so_str("fresh"), so_str("friend"), so_str("frisky"), so_str("frog"), so_str("frond"), so_str("front"), so_str("frost"), so_str("frosted"), so_str("frosty"), so_str("froth"), so_str("frothy"), so_str("frozen"), so_str("fruit"), so_str("fudge"), so_str("fuel"), so_str("full"), so_str("fume"), so_str("fungi"), so_str("fungus"), so_str("furnace"), so_str("furry"), so_str("fussy"), so_str("fuzzy"), so_str("gab"), so_str("gabby"), so_str("gag"), so_str("gal"), so_str("gale"), so_str("gallant"), so_str("gallop"), so_str("game"), so_str("gamut"), so_str("gangly"), so_str("gap"), so_str("garden"), so_str("garlic"), so_str("garnet"), so_str("gas"), so_str("gash"), so_str("gaudy"), so_str("gauge"), so_str("gauze"), so_str("gauzy"), so_str("gavel"), so_str("gawky"), so_str("gay"), so_str("gaze"), so_str("gear"), so_str("gecko"), so_str("gel"), so_str("geld"), so_str("gem"), so_str("gentle"), so_str("geode"), so_str("germ"), so_str("geyser"), so_str("ghost"), so_str("giant"), so_str("gibe"), so_str("giddy"), so_str("gift"), so_str("gifted"), so_str("gig"), so_str("gild"), so_str("gilded"), so_str("gill"), so_str("gimp"), so_str("gimpy"), so_str("gin"), so_str("ginger"), so_str("gird"), so_str("girder"), so_str("girth"), so_str("gist"), so_str("glacial"), so_str("glacier"), so_str("glade"), so_str("glair"), so_str("glare"), so_str("glass"), so_str("glassy"), so_str("gleam"), so_str("glean"), so_str("gleaned"), so_str("glib"), so_str("glide"), so_str("glided"), so_str("gliding"), so_str("glimpse"), so_str("glint"), so_str("glob"), so_str("global"), so_str("gloom"), so_str("gloomy"), so_str("gloss"), so_str("glove"), so_str("glow"), so_str("glowing"), so_str("glue"), so_str("glum"), so_str("gnarled"), so_str("gnarly"), so_str("gnaw"), so_str("gnome"), so_str("gnu"), so_str("goad"), so_str("goat"), so_str("gob"), so_str("goblet"), so_str("goblin"), so_str("godly"), so_str("gold"), so_str("golden"), so_str("golf"), so_str("golly"), so_str("gone"), so_str("gong"), so_str("gonzo"), so_str("good"), so_str("goopy"), so_str("goose"), so_str("gorge"), so_str("gorged"), so_str("gosh"), so_str("got"), so_str("gothic"), so_str("gourd"), so_str("gown"), so_str("grab"), so_str("grace"), so_str("graced"), so_str("grade"), so_str("graded"), so_str("graft"), so_str("grainy"), so_str("gram"), so_str("granary"), so_str("grand"), so_str("granite"), so_str("graph"), so_str("graphic"), so_str("grasp"), so_str("grasped"), so_str("grass"), so_str("grassy"), so_str("gravel"), so_str("gray"), so_str("graze"), so_str("grazing"), so_str("greasy"), so_str("greed"), so_str("greedy"), so_str("green"), so_str("greet"), so_str("grid"), so_str("grim"), so_str("grimed"), so_str("grimy"), so_str("grinch"), so_str("grind"), so_str("grip"), so_str("gripped"), so_str("grizzly"), so_str("groom"), so_str("grotto"), so_str("grout"), so_str("grove"), so_str("grow"), so_str("growing"), so_str("grub"), so_str("grubby"), so_str("gruff"), so_str("guarded"), so_str("guava"), so_str("guile"), so_str("gulch"), so_str("gull"), so_str("gully"), so_str("gulp"), so_str("gulped"), so_str("gum"), so_str("gummy"), so_str("guru"), so_str("gust"), so_str("gusto"), so_str("gusty"), so_str("gut"), so_str("habitat"), so_str("hacky"), so_str("hail"), so_str("haj"), so_str("hake"), so_str("hale"), so_str("half"), so_str("hall"), so_str("ham"), so_str("hammer"), so_str("hammy"), so_str("hand"), so_str("handy"), so_str("hang"), so_str("hap"), so_str("harbor"), so_str("hard"), so_str("hardy"), so_str("hare"), so_str("harm"), so_str("harmful"), so_str("harp"), so_str("harvest"), so_str("hasty"), so_str("hat"), so_str("hate"), so_str("hatred"), so_str("haunted"), so_str("haven"), so_str("hawk"), so_str("haze"), so_str("hazel"), so_str("head"), so_str("heal"), so_str("healing"), so_str("healthy"), so_str("heap"), so_str("heaped"), so_str("hearth"), so_str("heat"), so_str("heated"), so_str("heath"), so_str("heaven"), so_str("heavily"), so_str("heaving"), so_str("heavy"), so_str("hectic"), so_str("hedge"), so_str("helix"), so_str("helm"), so_str("helmed"), so_str("helmet"), so_str("hem"), so_str("hen"), so_str("herald"), so_str("herb"), so_str("herbal"), so_str("herd"), so_str("herded"), so_str("hermit"), so_str("heron"), so_str("hew"), so_str("hex"), so_str("hexagon"), so_str("hidden"), so_str("hide"), so_str("high"), so_str("hill"), so_str("hillock"), so_str("hilt"), so_str("hint"), so_str("hip"), so_str("hippy"), so_str("hit"), so_str("hive"), so_str("hoary"), so_str("hoax"), so_str("hob"), so_str("hobby"), so_str("hod"), so_str("hog"), so_str("hollow"), so_str("holm"), so_str("holy"), so_str("home"), so_str("homey"), so_str("hon"), so_str("honest"), so_str("honk"), so_str("honor"), so_str("hood"), so_str("hooded"), so_str("hook"), so_str("hoop"), so_str("hop"), so_str("hopped"), so_str("hopper"), so_str("horizon"), so_str("horn"), so_str("horned"), so_str("hornet"), so_str("hose"), so_str("hot"), so_str("howl"), so_str("howling"), so_str("hoy"), so_str("hub"), so_str("hue"), so_str("hulk"), so_str("hull"), so_str("humble"), so_str("hump"), so_str("humus"), so_str("hunger"), so_str("hunk"), so_str("hunt"), so_str("hunting"), so_str("hurt"), so_str("hurtled"), so_str("husband"), so_str("hushed"), so_str("hustle"), so_str("hut"), so_str("hybrid"), so_str("hyena"), so_str("hymn"), so_str("ice"), so_str("iceberg"), so_str("icicle"), so_str("idle"), so_str("igloo"), so_str("image"), so_str("imam"), so_str("immense"), so_str("immune"), so_str("imp"), so_str("impel"), so_str("impure"), so_str("inborn"), so_str("inch"), so_str("include"), so_str("indent"), so_str("infant"), so_str("infused"), so_str("ingot"), so_str("inhabit"), so_str("ink"), so_str("inlet"), so_str("inner"), so_str("insect"), so_str("insight"), so_str("insult"), so_str("intact"), so_str("intense"), so_str("inter"), so_str("inure"), so_str("inward"), so_str("ion"), so_str("iris"), so_str("iron"), so_str("island"), so_str("isthmus"), so_str("itch"), so_str("ivory"), so_str("ivy"), so_str("jab"), so_str("jade"), so_str("jag"), so_str("jagged"), so_str("jaguar"), so_str("jail"), so_str("jape"), so_str("jar"), so_str("jarred"), so_str("jasmine"), so_str("jasper"), so_str("jaunt"), so_str("jaunty"), so_str("jaw"), so_str("jawbone"), so_str("jay"), so_str("jeer"), so_str("jell"), so_str("jest"), so_str("jet"), so_str("jetty"), so_str("jib"), so_str("jibe"), so_str("jiffy"), so_str("jig"), so_str("jilt"), so_str("jingle"), so_str("jinx"), so_str("jogged"), so_str("jogging"), so_str("joined"), so_str("jolt"), so_str("jolted"), so_str("jostle"), so_str("jot"), so_str("jotted"), so_str("joust"), so_str("jovial"), so_str("joy"), so_str("judged"), so_str("jug"), so_str("juice"), so_str("juicy"), so_str("jumble"), so_str("jumbled"), so_str("jumpy"), so_str("jungle"), so_str("junior"), so_str("juniper"), so_str("jutty"), so_str("kayak"), so_str("keeled"), so_str("keen"), so_str("keep"), so_str("keeper"), so_str("keg"), so_str("kelp"), so_str("kern"), so_str("kestrel"), so_str("kettle"), so_str("key"), so_str("kiln"), so_str("kind"), so_str("kindled"), so_str("kindly"), so_str("kingdom"), so_str("kit"), so_str("kite"), so_str("kitten"), so_str("kitty"), so_str("knack"), so_str("knap"), so_str("knee"), so_str("kneecap"), so_str("kneel"), so_str("knife"), so_str("knifed"), so_str("knock"), so_str("knoll"), so_str("knot"), so_str("knotted"), so_str("kob"), so_str("koi"), so_str("kudzu"), so_str("lab"), so_str("lace"), so_str("lad"), so_str("ladle"), so_str("lag"), so_str("lagoon"), so_str("lake"), so_str("lam"), so_str("lamb"), so_str("lame"), so_str("lamp"), so_str("lance"), so_str("lanced"), so_str("land"), so_str("lane"), so_str("lantern"), so_str("lap"), so_str("lapse"), so_str("lapsed"), so_str("lapwing"), so_str("lard"), so_str("lardy"), so_str("large"), so_str("lark"), so_str("laser"), so_str("lasted"), so_str("latch"), so_str("lath"), so_str("lathed"), so_str("lauded"), so_str("lava"), so_str("lavish"), so_str("lawn"), so_str("lax"), so_str("layer"), so_str("layered"), so_str("lea"), so_str("leach"), so_str("lead"), so_str("leaden"), so_str("leaf"), so_str("lean"), so_str("leaped"), so_str("leapers"), so_str("leather"), so_str("ledge"), so_str("leek"), so_str("leered"), so_str("leg"), so_str("legend"), so_str("lemon"), so_str("lemur"), so_str("lend"), so_str("lens"), so_str("leopard"), so_str("less"), so_str("lessen"), so_str("level"), so_str("ley"), so_str("lichen"), so_str("lid"), so_str("lie"), so_str("lieu"), so_str("lifted"), so_str("light"), so_str("likely"), so_str("lilac"), so_str("lilt"), so_str("limber"), so_str("lime"), so_str("limited"), so_str("limo"), so_str("limp"), so_str("linden"), so_str("line"), so_str("linear"), so_str("linen"), so_str("liner"), so_str("lingo"), so_str("link"), so_str("lion"), so_str("lip"), so_str("lisp"), so_str("listed"), so_str("lit"), so_str("lively"), so_str("liver"), so_str("lizard"), so_str("lizards"), so_str("llama"), so_str("load"), so_str("loaded"), so_str("loaf"), so_str("loam"), so_str("lob"), so_str("lobe"), so_str("lobster"), so_str("local"), so_str("lock"), so_str("locked"), so_str("lodge"), so_str("loft"), so_str("lofted"), so_str("lofty"), so_str("log"), so_str("logic"), so_str("logical"), so_str("long"), so_str("longing"), so_str("loom"), so_str("loon"), so_str("looped"), so_str("loosen"), so_str("lop"), so_str("lopped"), so_str("lore"), so_str("lost"), so_str("lotus"), so_str("loud"), so_str("lour"), so_str("louse"), so_str("lout"), so_str("lowland"), so_str("lowly"), so_str("loyalty"), so_str("lucent"), so_str("lucid"), so_str("luff"), so_str("lug"), so_str("lum"), so_str("lumber"), so_str("lumen"), so_str("lump"), so_str("lumped"), so_str("lumpy"), so_str("lunar"), so_str("lung"), so_str("lunged"), so_str("lupine"), so_str("lurk"), so_str("lurking"), so_str("lush"), so_str("lushy"), so_str("luster"), so_str("lux"), so_str("lynx"), so_str("mace"), so_str("made"), so_str("mag"), so_str("magma"), so_str("maize"), so_str("mallow"), so_str("malt"), so_str("mammoth"), so_str("mangle"), so_str("mangled"), so_str("mangy"), so_str("manic"), so_str("manly"), so_str("manor"), so_str("mantis"), so_str("map"), so_str("maple"), so_str("marble"), so_str("marbled"), so_str("mark"), so_str("marsh"), so_str("marshy"), so_str("marten"), so_str("martin"), so_str("marvel"), so_str("marvy"), so_str("mash"), so_str("massed"), so_str("mast"), so_str("mat"), so_str("matted"), so_str("maw"), so_str("maze"), so_str("meadow"), so_str("meadows"), so_str("meager"), so_str("meal"), so_str("mealy"), so_str("mellow"), so_str("melon"), so_str("melted"), so_str("melting"), so_str("mending"), so_str("mere"), so_str("merit"), so_str("merlin"), so_str("mesh"), so_str("meshed"), so_str("metal"), so_str("meteor"), so_str("micro"), so_str("mid"), so_str("midday"), so_str("middle"), so_str("might"), so_str("mild"), so_str("mildew"), so_str("milk"), so_str("milky"), so_str("mill"), so_str("millet"), so_str("mime"), so_str("mimic"), so_str("mine"), so_str("mineral"), so_str("mink"), so_str("mint"), so_str("minty"), so_str("minx"), so_str("mirror"), so_str("mirth"), so_str("mission"), so_str("mist"), so_str("misted"), so_str("mitten"), so_str("mob"), so_str("mobbed"), so_str("mocha"), so_str("mock"), so_str("mod"), so_str("mode"), so_str("model"), so_str("modern"), so_str("modest"), so_str("mogul"), so_str("mole"), so_str("molt"), so_str("molted"), so_str("molten"), so_str("mom"), so_str("monarch"), so_str("monk"), so_str("monsoon"), so_str("monster"), so_str("month"), so_str("moon"), so_str("moor"), so_str("moose"), so_str("mop"), so_str("mopped"), so_str("mops"), so_str("more"), so_str("morph"), so_str("mortal"), so_str("mortar"), so_str("mosaic"), so_str("moss"), so_str("mosses"), so_str("mossy"), so_str("moth"), so_str("mother"), so_str("motor"), so_str("mottled"), so_str("mound"), so_str("mount"), so_str("mounted"), so_str("mouse"), so_str("moused"), so_str("mousy"), so_str("mouth"), so_str("mow"), so_str("much"), so_str("muck"), so_str("mucky"), so_str("mud"), so_str("muddy"), so_str("mug"), so_str("mulch"), so_str("mule"), so_str("mulled"), so_str("murk"), so_str("mussel"), so_str("muted"), so_str("mutt"), so_str("mutter"), so_str("myrrh"), so_str("mystic"), so_str("nab"), so_str("nag"), so_str("nail"), so_str("naive"), so_str("nan"), so_str("nap"), so_str("napkin"), so_str("narrow"), so_str("natty"), so_str("naval"), so_str("near"), so_str("nebula"), so_str("neck"), so_str("needle"), so_str("needy"), so_str("nerve"), so_str("nervy"), so_str("nest"), so_str("nestle"), so_str("nestled"), so_str("net"), so_str("nettle"), so_str("neutral"), so_str("new"), so_str("newborn"), so_str("newt"), so_str("nib"), so_str("nibbled"), so_str("nickel"), so_str("nigh"), so_str("night"), so_str("nimble"), so_str("nimbus"), so_str("nine"), so_str("nip"), so_str("nippy"), so_str("noble"), so_str("nod"), so_str("node"), so_str("nog"), so_str("noisy"), so_str("nominal"), so_str("none"), so_str("noodle"), so_str("noon"), so_str("norm"), so_str("normal"), so_str("north"), so_str("nose"), so_str("nostril"), so_str("notable"), so_str("notch"), so_str("note"), so_str("noun"), so_str("nourish"), so_str("nude"), so_str("nudged"), so_str("nugget"), so_str("numb"), so_str("numbed"), so_str("nurse"), so_str("nut"), so_str("nutty"), so_str("nuzzled"), so_str("nymph"), so_str("oaf"), so_str("oak"), so_str("oaken"), so_str("oat"), so_str("obi"), so_str("oboe"), so_str("obscure"), so_str("ocean"), so_str("ocelot"), so_str("ochre"), so_str("octave"), so_str("odd"), so_str("odor"), so_str("offset"), so_str("ogre"), so_str("ohm"), so_str("old"), so_str("olive"), so_str("omen"), so_str("once"), so_str("ongoing"), so_str("onion"), so_str("onset"), so_str("onyx"), so_str("opal"), so_str("open"), so_str("opened"), so_str("opening"), so_str("opt"), so_str("optic"), so_str("oral"), so_str("orange"), so_str("orb"), so_str("orchard"), so_str("orchid"), so_str("order"), so_str("ordered"), so_str("ores"), so_str("organic"), so_str("orient"), so_str("oryx"), so_str("osprey"), so_str("otter"), so_str("ounce"), so_str("ousted"), so_str("outer"), so_str("outrun"), so_str("outside"), so_str("outward"), so_str("oval"), so_str("oven"), so_str("overlap"), so_str("ovoid"), so_str("owe"), so_str("owl"), so_str("owlish"), so_str("oxide"), so_str("oyster"), so_str("ozone"), so_str("pack"), so_str("package"), so_str("packed"), so_str("pad"), so_str("paddle"), so_str("paddock"), so_str("page"), so_str("paint"), so_str("pal"), so_str("pallet"), so_str("pallid"), so_str("palm"), so_str("palsy"), so_str("pamper"), so_str("pan"), so_str("panel"), so_str("pang"), so_str("panic"), so_str("panning"), so_str("pansy"), so_str("paper"), so_str("par"), so_str("parch"), so_str("park"), so_str("parr"), so_str("parrot"), so_str("parsley"), so_str("parsnip"), so_str("parted"), so_str("passage"), so_str("passed"), so_str("pastel"), so_str("pasture"), so_str("pasty"), so_str("patch"), so_str("patched"), so_str("path"), so_str("patter"), so_str("pattern"), so_str("pave"), so_str("paw"), so_str("pay"), so_str("pea"), so_str("peach"), so_str("peak"), so_str("pear"), so_str("peat"), so_str("pebble"), so_str("peck"), so_str("peel"), so_str("peeling"), so_str("peering"), so_str("peg"), so_str("pegged"), so_str("pelt"), so_str("pelting"), so_str("pen"), so_str("penned"), so_str("people"), so_str("pep"), so_str("peppy"), so_str("perch"), so_str("perched"), so_str("perfect"), so_str("perked"), so_str("perky"), so_str("person"), so_str("pesky"), so_str("pestle"), so_str("petal"), so_str("petty"), so_str("pew"), so_str("phase"), so_str("piano"), so_str("picked"), so_str("picky"), so_str("pie"), so_str("pierced"), so_str("pig"), so_str("pigeon"), so_str("pike"), so_str("pillar"), so_str("pillow"), so_str("pilot"), so_str("pin"), so_str("pine"), so_str("piney"), so_str("pink"), so_str("pinned"), so_str("pit"), so_str("pitch"), so_str("pith"), so_str("pithy"), so_str("pivot"), so_str("pixie"), so_str("place"), so_str("placed"), so_str("placid"), so_str("plaid"), so_str("plan"), so_str("plane"), so_str("planed"), so_str("planet"), so_str("plank"), so_str("plant"), so_str("plate"), so_str("plateau"), so_str("plated"), so_str("play"), so_str("played"), so_str("plaza"), so_str("pleat"), so_str("plod"), so_str("plodded"), so_str("plop"), so_str("plover"), so_str("plow"), so_str("plowed"), so_str("pluck"), so_str("plum"), so_str("plumage"), so_str("plume"), so_str("plump"), so_str("plunge"), so_str("plunged"), so_str("plunk"), so_str("pock"), so_str("pod"), so_str("podgy"), so_str("poem"), so_str("poi"), so_str("point"), so_str("pointed"), so_str("poise"), so_str("poised"), so_str("poke"), so_str("polar"), so_str("pole"), so_str("polka"), so_str("pond"), so_str("pool"), so_str("pooled"), so_str("poplar"), so_str("popped"), so_str("poppy"), so_str("popular"), so_str("porch"), so_str("pore"), so_str("porky"), so_str("porous"), so_str("port"), so_str("portly"), so_str("pose"), so_str("post"), so_str("posted"), so_str("posy"), so_str("pot"), so_str("potted"), so_str("potter"), so_str("pottery"), so_str("pouch"), so_str("pound"), so_str("poured"), so_str("pout"), so_str("pouty"), so_str("powder"), so_str("power"), so_str("pox"), so_str("prawn"), so_str("preen"), so_str("preened"), so_str("press"), so_str("pressed"), so_str("prey"), so_str("price"), so_str("prickly"), so_str("primal"), so_str("primp"), so_str("prism"), so_str("privy"), so_str("prize"), so_str("probe"), so_str("process"), so_str("produce"), so_str("prone"), so_str("prong"), so_str("proof"), so_str("prop"), so_str("proper"), so_str("prose"), so_str("proud"), so_str("provide"), so_str("prow"), so_str("prune"), so_str("pry"), so_str("pub"), so_str("puddle"), so_str("pudgy"), so_str("puff"), so_str("pulled"), so_str("pulp"), so_str("pulpy"), so_str("pulsar"), so_str("pumice"), so_str("pump"), so_str("pumped"), so_str("pun"), so_str("punch"), so_str("punky"), so_str("pup"), so_str("pure"), so_str("purity"), so_str("pursuit"), so_str("push"), so_str("pushing"), so_str("pushy"), so_str("pyramid"), so_str("quail"), so_str("quality"), so_str("quartz"), so_str("quay"), so_str("queen"), so_str("query"), so_str("quickly"), so_str("quiet"), so_str("quill"), so_str("quince"), so_str("quip"), so_str("quirk"), so_str("quiver"), so_str("quota"), so_str("rabbit"), so_str("racer"), so_str("racked"), so_str("rad"), so_str("radar"), so_str("radial"), so_str("radish"), so_str("radon"), so_str("rafter"), so_str("rag"), so_str("ragged"), so_str("raid"), so_str("rain"), so_str("rainbow"), so_str("rained"), so_str("rakish"), so_str("rallied"), so_str("rally"), so_str("ram"), so_str("rammed"), so_str("ramp"), so_str("rampant"), so_str("ranch"), so_str("rancid"), so_str("rang"), so_str("range"), so_str("ranged"), so_str("rangy"), so_str("rank"), so_str("rant"), so_str("rapid"), so_str("rapidly"), so_str("rapped"), so_str("raptor"), so_str("rascal"), so_str("rasp"), so_str("rat"), so_str("rattle"), so_str("ratty"), so_str("rave"), so_str("raven"), so_str("ravine"), so_str("ravines"), so_str("raw"), so_str("rawly"), so_str("ray"), so_str("reach"), so_str("realm"), so_str("reason"), so_str("reb"), so_str("rebel"), so_str("reddish"), so_str("reed"), so_str("reedy"), so_str("reef"), so_str("reek"), so_str("reel"), so_str("ref"), so_str("refuge"), so_str("relaxed"), so_str("reliant"), so_str("rely"), so_str("remnant"), so_str("rend"), so_str("render"), so_str("renewal"), so_str("rep"), so_str("repair"), so_str("repel"), so_str("reptile"), so_str("require"), so_str("reserve"), so_str("resin"), so_str("resolve"), so_str("rest"), so_str("rested"), so_str("resting"), so_str("retreat"), so_str("retro"), so_str("rev"), so_str("rib"), so_str("ribcage"), so_str("rich"), so_str("ridge"), so_str("rife"), so_str("rifled"), so_str("rift"), so_str("rim"), so_str("rind"), so_str("ring"), so_str("ringed"), so_str("rink"), so_str("riot"), so_str("rip"), so_str("ripple"), so_str("rise"), so_str("risk"), so_str("risky"), so_str("river"), so_str("rivet"), so_str("roam"), so_str("roamed"), so_str("roan"), so_str("roar"), so_str("roared"), so_str("rob"), so_str("robe"), so_str("robin"), so_str("robust"), so_str("rock"), so_str("rocky"), so_str("rod"), so_str("rodent"), so_str("roe"), so_str("role"), so_str("roller"), so_str("rolling"), so_str("romp"), so_str("roof"), so_str("rooftop"), so_str("roomy"), so_str("roost"), so_str("rooted"), so_str("rope"), so_str("roped"), so_str("rort"), so_str("rose"), so_str("rot"), so_str("rough"), so_str("roughed"), so_str("round"), so_str("rounded"), so_str("rout"), so_str("route"), so_str("routine"), so_str("row"), so_str("rowan"), so_str("rowdy"), so_str("rub"), so_str("ruddy"), so_str("rude"), so_str("rue"), so_str("rug"), so_str("rugged"), so_str("ruler"), so_str("rum"), so_str("rummy"), so_str("rumpled"), so_str("run"), so_str("rung"), so_str("runic"), so_str("runty"), so_str("rush"), so_str("russet"), so_str("rusted"), so_str("rustle"), so_str("rustled"), so_str("rusty"), so_str("rut"), so_str("rye"), so_str("sack"), so_str("safe"), so_str("sag"), so_str("sage"), so_str("sagging"), so_str("sail"), so_str("sailed"), so_str("saline"), so_str("sallow"), so_str("salmon"), so_str("salt"), so_str("salted"), so_str("sand"), so_str("sandbar"), so_str("sandy"), so_str("sap"), so_str("sauce"), so_str("savanna"), so_str("save"), so_str("savor"), so_str("savvy"), so_str("saw"), so_str("sax"), so_str("scald"), so_str("scale"), so_str("scalp"), so_str("scan"), so_str("scant"), so_str("scar"), so_str("scarce"), so_str("scarf"), so_str("scarlet"), so_str("scarred"), so_str("scatter"), so_str("scone"), so_str("scoop"), so_str("scope"), so_str("score"), so_str("scoured"), so_str("scout"), so_str("scow"), so_str("scowl"), so_str("scrape"), so_str("scrub"), so_str("scruffy"), so_str("scud"), so_str("scummy"), so_str("scythe"), so_str("sea"), so_str("seabird"), so_str("seal"), so_str("sealed"), so_str("season"), so_str("seasons"), so_str("secret"), so_str("sedge"), so_str("seed"), so_str("seedy"), so_str("seemed"), so_str("seep"), so_str("seeped"), so_str("sense"), so_str("serene"), so_str("serum"), so_str("settle"), so_str("shaded"), so_str("shaky"), so_str("shale"), so_str("shame"), so_str("shape"), so_str("shaped"), so_str("shard"), so_str("shark"), so_str("sharp"), so_str("shaved"), so_str("shawl"), so_str("shed"), so_str("sheen"), so_str("sheep"), so_str("sheet"), so_str("shelf"), so_str("shell"), so_str("shelter"), so_str("shift"), so_str("shifted"), so_str("shim"), so_str("shimmer"), so_str("shin"), so_str("shiny"), so_str("ship"), so_str("shod"), so_str("shop"), so_str("shore"), so_str("shored"), so_str("short"), so_str("shot"), so_str("shovel"), so_str("show"), so_str("shrew"), so_str("shrimp"), so_str("shrub"), so_str("shrunk"), so_str("shun"), so_str("shut"), so_str("shy"), so_str("sickle"), so_str("sienna"), so_str("sigh"), so_str("sight"), so_str("silk"), so_str("silky"), so_str("sill"), so_str("silver"), so_str("simmer"), so_str("simple"), so_str("sin"), so_str("singed"), so_str("sink"), so_str("sinking"), so_str("sip"), so_str("sipped"), so_str("sister"), so_str("sit"), so_str("six"), so_str("sixth"), so_str("size"), so_str("skate"), so_str("skated"), so_str("skewed"), so_str("ski"), so_str("skid"), so_str("skiff"), so_str("skill"), so_str("skimp"), so_str("skin"), so_str("skit"), so_str("skulk"), so_str("skunk"), so_str("sky"), so_str("skyward"), so_str("slab"), so_str("slam"), so_str("slap"), so_str("slat"), so_str("slate"), so_str("slated"), so_str("sleek"), so_str("sleep"), so_str("sleepy"), so_str("sleet"), so_str("slender"), so_str("slew"), so_str("sliced"), so_str("slid"), so_str("slide"), so_str("slim"), so_str("slimy"), so_str("slip"), so_str("sliver"), so_str("slope"), so_str("sloped"), so_str("sloping"), so_str("sloppy"), so_str("slosh"), so_str("sloth"), so_str("slow"), so_str("slump"), so_str("slung"), so_str("sly"), so_str("small"), so_str("smart"), so_str("smear"), so_str("smell"), so_str("smelly"), so_str("smelt"), so_str("smile"), so_str("smoke"), so_str("smoky"), so_str("smolder"), so_str("smooth"), so_str("smudged"), so_str("smug"), so_str("snag"), so_str("snail"), so_str("snake"), so_str("snaking"), so_str("snap"), so_str("snappy"), so_str("snare"), so_str("sneak"), so_str("sniff"), so_str("snipe"), so_str("snippet"), so_str("snore"), so_str("snout"), so_str("snow"), so_str("snub"), so_str("soak"), so_str("soaked"), so_str("soared"), so_str("sob"), so_str("sod"), so_str("sodden"), so_str("soft"), so_str("soggy"), so_str("soil"), so_str("sol"), so_str("solar"), so_str("sole"), so_str("solid"), so_str("somber"), so_str("soot"), so_str("sooted"), so_str("sooty"), so_str("sop"), so_str("sorrel"), so_str("sort"), so_str("sorted"), so_str("south"), so_str("sow"), so_str("sown"), so_str("soy"), so_str("spa"), so_str("spade"), so_str("span"), so_str("spark"), so_str("sparrow"), so_str("sparse"), so_str("spawn"), so_str("spear"), so_str("spec"), so_str("special"), so_str("species"), so_str("speck"), so_str("speed"), so_str("spice"), so_str("spiced"), so_str("spider"), so_str("spiky"), so_str("spill"), so_str("spin"), so_str("spindle"), so_str("spine"), so_str("spire"), so_str("spit"), so_str("splash"), so_str("spongy"), so_str("spoof"), so_str("spool"), so_str("sport"), so_str("spot"), so_str("spotted"), so_str("spotty"), so_str("spout"), so_str("sprang"), so_str("sprat"), so_str("sprawl"), so_str("spray"), so_str("sprig"), so_str("spring"), so_str("sprout"), so_str("spruce"), so_str("spry"), so_str("spunk"), so_str("spur"), so_str("squall"), so_str("squared"), so_str("squid"), so_str("squirm"), so_str("stable"), so_str("staff"), so_str("stag"), so_str("stain"), so_str("staked"), so_str("stale"), so_str("stalk"), so_str("stall"), so_str("stalled"), so_str("stamp"), so_str("stand"), so_str("staple"), so_str("star"), so_str("stare"), so_str("stared"), so_str("stark"), so_str("stash"), so_str("stated"), so_str("static"), so_str("stayed"), so_str("steady"), so_str("stealth"), so_str("steamy"), so_str("steel"), so_str("steep"), so_str("steeped"), so_str("steer"), so_str("stem"), so_str("step"), so_str("steppe"), so_str("stew"), so_str("sticky"), so_str("stiff"), so_str("sting"), so_str("stir"), so_str("stirred"), so_str("stock"), so_str("stoic"), so_str("stone"), so_str("stoned"), so_str("stored"), so_str("stork"), so_str("storm"), so_str("stormy"), so_str("story"), so_str("stout"), so_str("stove"), so_str("stowed"), so_str("strap"), so_str("straw"), so_str("stray"), so_str("strip"), so_str("stroll"), so_str("strong"), so_str("stub"), so_str("stuck"), so_str("stuffy"), so_str("stump"), so_str("stung"), so_str("sturdy"), so_str("sty"), so_str("style"), so_str("styled"), so_str("suave"), so_str("subtle"), so_str("sue"), so_str("sugar"), so_str("sulky"), so_str("sultry"), so_str("sum"), so_str("summer"), so_str("summit"), so_str("sun"), so_str("sunbeam"), so_str("sunlit"), so_str("sunrise"), so_str("sunset"), so_str("sup"), so_str("supple"), so_str("surf"), so_str("surface"), so_str("surge"), so_str("surly"), so_str("swallow"), so_str("swamp"), so_str("swampy"), so_str("swan"), so_str("swarm"), so_str("swash"), so_str("sweep"), so_str("sweet"), so_str("swell"), so_str("swift"), so_str("swig"), so_str("swipe"), so_str("swirl"), so_str("swirled"), so_str("swoop"), so_str("tab"), so_str("tack"), so_str("tackle"), so_str("tad"), so_str("taffy"), so_str("taiga"), so_str("tail"), so_str("tale"), so_str("tall"), so_str("talon"), so_str("tame"), so_str("tamp"), so_str("tan"), so_str("tandem"), so_str("tang"), so_str("tangle"), so_str("tangy"), so_str("tap"), so_str("tape"), so_str("tapered"), so_str("tapir"), so_str("tar"), so_str("tardy"), so_str("tarn"), so_str("tartan"), so_str("taste"), so_str("taunt"), so_str("taut"), so_str("tawny"), so_str("teach"), so_str("teak"), so_str("teal"), so_str("tear"), so_str("tee"), so_str("tempest"), so_str("temple"), so_str("tempo"), so_str("ten"), so_str("tend"), so_str("tended"), so_str("tender"), so_str("tent"), so_str("tepid"), so_str("term"), so_str("terra"), so_str("test"), so_str("tested"), so_str("testy"), so_str("texture"), so_str("thatch"), so_str("thick"), so_str("thicket"), so_str("thin"), so_str("thinned"), so_str("thistle"), so_str("thorn"), so_str("thorned"), so_str("thorny"), so_str("thrush"), so_str("thumb"), so_str("thunder"), so_str("thyme"), so_str("tic"), so_str("tick"), so_str("tie"), so_str("tiff"), so_str("tiger"), so_str("tight"), so_str("till"), so_str("tilt"), so_str("timber"), so_str("tin"), so_str("tinge"), so_str("tingle"), so_str("tinted"), so_str("tip"), so_str("tipped"), so_str("tissue"), so_str("toad"), so_str("toasty"), so_str("toe"), so_str("tog"), so_str("token"), so_str("tomb"), so_str("ton"), so_str("tone"), so_str("tong"), so_str("tongue"), so_str("tool"), so_str("tooth"), so_str("top"), so_str("topaz"), so_str("topped"), so_str("toppled"), so_str("topsoil"), so_str("torn"), so_str("torrent"), so_str("toss"), so_str("tossed"), so_str("tot"), so_str("totem"), so_str("toucan"), so_str("touched"), so_str("tout"), so_str("tow"), so_str("tower"), so_str("town"), so_str("toxic"), so_str("toy"), so_str("trace"), so_str("traced"), so_str("track"), so_str("trade"), so_str("traded"), so_str("trail"), so_str("train"), so_str("trap"), so_str("tray"), so_str("tree"), so_str("treed"), so_str("treetop"), so_str("trend"), so_str("trial"), so_str("tribe"), so_str("trice"), so_str("trim"), so_str("trimmed"), so_str("trip"), so_str("trod"), so_str("trot"), so_str("trouble"), so_str("trout"), so_str("trove"), so_str("trowel"), so_str("truant"), so_str("truce"), so_str("true"), so_str("truly"), so_str("trunk"), so_str("truss"), so_str("tub"), so_str("tuck"), so_str("tuft"), so_str("tug"), so_str("tulip"), so_str("tumbled"), so_str("tumor"), so_str("tump"), so_str("tundra"), so_str("tune"), so_str("tunic"), so_str("turbid"), so_str("turbine"), so_str("turf"), so_str("turned"), so_str("turnip"), so_str("turret"), so_str("tusk"), so_str("twang"), so_str("tweed"), so_str("twig"), so_str("twin"), so_str("twirl"), so_str("twist"), so_str("twisted"), so_str("type"), so_str("typical"), so_str("udder"), so_str("ulcer"), so_str("ultra"), so_str("umbra"), so_str("ump"), so_str("uncover"), so_str("under"), so_str("unearth"), so_str("uneven"), so_str("unfit"), so_str("unfold"), so_str("uniform"), so_str("union"), so_str("unique"), so_str("unity"), so_str("unknown"), so_str("unlit"), so_str("unruly"), so_str("unusual"), so_str("upper"), so_str("upright"), so_str("upset"), so_str("urban"), so_str("urgency"), so_str("urn"), so_str("vacant"), so_str("valley"), so_str("van"), so_str("vapid"), so_str("vapor"), so_str("vat"), so_str("vault"), so_str("vein"), so_str("veiny"), so_str("velvet"), so_str("vent"), so_str("venture"), so_str("verdant"), so_str("vernal"), so_str("vest"), so_str("vested"), so_str("vestige"), so_str("vet"), so_str("vibrant"), so_str("view"), so_str("viewed"), so_str("vigor"), so_str("vim"), so_str("vine"), so_str("vinyl"), so_str("violet"), so_str("viper"), so_str("vis"), so_str("viscid"), so_str("visible"), so_str("visor"), so_str("vista"), so_str("vivid"), so_str("vixen"), so_str("vocal"), so_str("vogue"), so_str("vole"), so_str("volt"), so_str("vortex"), so_str("vow"), so_str("wad"), so_str("waft"), so_str("wag"), so_str("wage"), so_str("wail"), so_str("wake"), so_str("walk"), so_str("wall"), so_str("walled"), so_str("waltz"), so_str("wand"), so_str("wander"), so_str("war"), so_str("ward"), so_str("warm"), so_str("warmest"), so_str("warmly"), so_str("warmth"), so_str("warning"), so_str("washed"), so_str("wasp"), so_str("waste"), so_str("wasted"), so_str("watch"), so_str("water"), so_str("wax"), so_str("weak"), so_str("weasel"), so_str("weave"), so_str("web"), so_str("wed"), so_str("wedge"), so_str("weedy"), so_str("weekly"), so_str("welded"), so_str("well"), so_str("welt"), so_str("west"), so_str("wet"), so_str("wetland"), so_str("wharf"), so_str("wheat"), so_str("wheel"), so_str("which"), so_str("while"), so_str("whim"), so_str("whirl"), so_str("white"), so_str("wick"), so_str("wide"), so_str("wider"), so_str("wife"), so_str("wig"), so_str("wild"), so_str("willing"), so_str("willow"), so_str("win"), so_str("winch"), so_str("wind"), so_str("winded"), so_str("winding"), so_str("wine"), so_str("wing"), so_str("winged"), so_str("winter"), so_str("wiped"), so_str("wire"), so_str("wisdom"), so_str("wise"), so_str("wish"), so_str("wisp"), so_str("wit"), so_str("wither"), so_str("witty"), so_str("woe"), so_str("wolf"), so_str("woman"), so_str("wombat"), so_str("wonder"), so_str("woo"), so_str("wood"), so_str("wooden"), so_str("woody"), so_str("wool"), so_str("worked"), so_str("world"), so_str("worm"), so_str("worried"), so_str("worse"), so_str("worst"), so_str("worth"), so_str("worthy"), so_str("wreck"), so_str("wren"), so_str("wrist"), so_str("writ"), so_str("written"), so_str("wrong"), so_str("yacht"), so_str("yak"), so_str("yam"), so_str("yanked"), so_str("yap"), so_str("yarn"), so_str("yellow"), so_str("yelping"), so_str("yen"), so_str("yielded"), so_str("yip"), so_str("yon"), so_str("young"), so_str("younger"), so_str("yup"), so_str("zag"), so_str("zap"), so_str("zealous"), so_str("zebra"), so_str("zephyr"), so_str("zested"), so_str("zesty"), so_str("zig"), so_str("zinc"), so_str("zip"), so_str("zone"), so_str("zoo")};

// -- Forward declarations --
static int64_t wordLookup(so_String word);
static bool isSeparator(so_rune r);
static so_R_f64_f64 gridIndexToLatLon(int64_t gi);
static int64_t clampY(int64_t y);
static int64_t wrapX(int64_t x, int64_t y);
static etak_GridPosResult decodeToGrid(so_String addr);
static so_R_str_err encodeFromGrid(int64_t y, int64_t x);
static int64_t rowWidth(int64_t y);
static int64_t rowStart(int64_t y);
static so_R_f64_f64 destination(double lat, double lon, double bearingDeg, double distM);
static double bearingBetween(double lat1, double lon1, double lat2, double lon2);
static double distanceM(double lat1, double lon1, double lat2, double lon2);
static int64_t mulmod(int64_t a, int64_t b, int64_t m);
static int64_t lonToX(double l, int64_t ny);
static double antiLonFn(double l);
static so_String olcStrip(so_String s);
static so_R_f64_err toMetres(double value, so_String unit);
static so_R_f64_err fromMetres(double metres, so_String unit);
static so_R_f64_err unitFactor(so_String unit);
static double meridionalArc(double phi);

// -- const.go --

// -- decode.go --

// wordLookup returns the dictionary index of word, or -1 if not found.
// Linear scan — O(n) at n=3000.
static int64_t wordLookup(so_String word) {
    for (int64_t i = (int64_t)(0); i < etak_DictSize; i++) {
        if (so_string_eq(words[i], word)) {
            return i;
        }
    }
    return -1;
}

// isSeparator reports whether r is an accepted word separator.
static bool isSeparator(so_rune r) {
    return r == U'.' || r == U'-' || r == U'_' || r == U' ';
}

// Decode converts a 4-word address to lat/lon.
// Returns a LatLonResult — So requires {T}Result structs for (struct, error) returns.
etak_LatLonResult etak_Decode(so_String address) {
    so_Slice parts = strings_FieldsFunc(strings_ToLower(address), isSeparator);
    if (so_len(parts) != etak_TotalWords) {
        return (etak_LatLonResult){.val = (etak_LatLon){}, .err = etak_ErrWrongWordCount};
    }
    int64_t shuffled = 0;
    for (so_int _ = 0; _ < so_len(parts); _++) {
        so_String word = so_at(so_String, parts, _);
        int64_t idx = wordLookup(word);
        if (idx < 0) {
            return (etak_LatLonResult){.val = (etak_LatLon){}, .err = etak_ErrUnknownWord};
        }
        shuffled = shuffled * etak_DictSize + idx;
    }
    int64_t gi = mulmod(shuffled, etak_ShuffleInv, etak_TotalCombos);
    so_R_f64_f64 _res1 = gridIndexToLatLon(gi);
    double lat = _res1.val;
    double lon = _res1.val2;
    return (etak_LatLonResult){.val = (etak_LatLon){.Lat = lat, .Lon = lon}, .err = NULL};
}

// gridIndexToLatLon converts a flat sinusoidal grid index to lat/lon.
// Returns (float64, float64) — the (T1, T2) two-value pattern, no struct needed.
static so_R_f64_f64 gridIndexToLatLon(int64_t gi) {
    double sinPhi = (double)(gi) / gridFactor - 1.0;
    if (sinPhi > 1.0) {
        sinPhi = 1.0;
    }
    if (sinPhi < -1.0) {
        sinPhi = -1.0;
    }
    int64_t y = (int64_t)((math_Asin(sinPhi) + math_Pi / 2) * (double)(etak_LatDivs) / math_Pi);
    if (y >= etak_LatDivs) {
        y = etak_LatDivs - 1;
    }
    if (y < 0) {
        y = 0;
    }
    for (; y > 0 && rowStart(y) > gi;) {
        y--;
    }
    for (; y < etak_LatDivs - 1 && rowStart(y + 1) <= gi;) {
        y++;
    }
    int64_t x = gi - rowStart(y);
    int64_t w = rowWidth(y);
    if (x >= w) {
        x = w - 1;
    }
    double phiCenter = -math_Pi / 2 + ((double)(y) + 0.5) * math_Pi / (double)(etak_LatDivs);
    double lat = phiCenter * 180.0 / math_Pi;
    double lon = (((double)(x) + 0.5) / (double)(w)) * 360.0 - 180.0;
    return (so_R_f64_f64){.val = lat, .val2 = lon};
}

// ── Internal grid helpers ──────────────────────────────────────────────────
static int64_t clampY(int64_t y) {
    if (y < 0) {
        return 0;
    }
    if (y >= etak_LatDivs) {
        return etak_LatDivs - 1;
    }
    return y;
}

static int64_t wrapX(int64_t x, int64_t y) {
    int64_t w = rowWidth(y);
    return ((x % w) + w) % w;
}

// decodeToGrid returns the (y, x) grid cell indices for an address.
// Returns (GridPos, error) — struct wraps the two int64 values.
static etak_GridPosResult decodeToGrid(so_String addr) {
    etak_LatLonResult _res1 = etak_Decode(addr);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (etak_GridPosResult){.val = (etak_GridPos){}, .err = err};
    }
    double lat = ll.Lat;
    double lon = ll.Lon;
    if (lon > 180) {
        lon = math_Mod(lon + 180, 360) - 180;
    }
    if (lat >= 90) {
        lat = 90 - 1e-10;
    }
    if (lat <= -90) {
        lat = -90 + 1e-10;
    }
    int64_t y = (int64_t)((lat + 90.0) / 180.0 * (double)(etak_LatDivs));
    if (y >= etak_LatDivs) {
        y = etak_LatDivs - 1;
    }
    int64_t w = rowWidth(y);
    int64_t x = (int64_t)((lon + 180.0) / 360.0 * (double)(w));
    if (x >= w) {
        x = w - 1;
    }
    if (x < 0) {
        x = 0;
    }
    return (etak_GridPosResult){.val = (etak_GridPos){.Y = y, .X = x}, .err = NULL};
}

static so_R_str_err encodeFromGrid(int64_t y, int64_t x) {
    y = clampY(y);
    x = wrapX(x, y);
    so_R_f64_f64 _res1 = gridIndexToLatLon(rowStart(y) + x);
    double lat = _res1.val;
    double lon = _res1.val2;
    return etak_Encode(lat, lon);
}

// -- encode.go --

// rowWidth returns the number of longitude cells in sinusoidal grid row y.
// Uses the latitude of the row's centre for the cosine calculation.
static int64_t rowWidth(int64_t y) {
    double phiCenter = -math_Pi / 2 + ((double)(y) + 0.5) * math_Pi / (double)(etak_LatDivs);
    int64_t w = (int64_t)((double)(etak_LonDivsEq) * math_Cos(phiCenter));
    if (w < 1) {
        return 1;
    }
    return w;
}

// rowStart returns the cumulative cell count for all rows before row y.
// Uses the sine-integral formula for O(1) computation:
//
//	row_start(y) = floor(gridFactor * (sin(φ_bottom(y)) + 1))
static int64_t rowStart(int64_t y) {
    if (y == 0) {
        return 0;
    }
    double phiBottom = -math_Pi / 2 + (double)(y) * math_Pi / (double)(etak_LatDivs);
    return (int64_t)(gridFactor * (math_Sin(phiBottom) + 1));
}

// Encode converts a latitude/longitude to a 4-word etak address.
//
// Uses a sinusoidal equal-area grid: every cell covers ~6.3 m² (~2.51 m per
// side) regardless of latitude. Output is identical to the main Go package.
so_R_str_err etak_Encode(double lat, double lon) {
    if (lat < -90 || lat > 90) {
        return (so_R_str_err){.val = so_str(""), .err = etak_ErrLatOutOfRange};
    }
    if (lon < -180 || lon > 180) {
        return (so_R_str_err){.val = so_str(""), .err = etak_ErrLonOutOfRange};
    }
    // Clamp poles away from the singularity.
    if (lat >= 90) {
        lat = 90 - 1e-10;
    }
    if (lat <= -90) {
        lat = -90 + 1e-10;
    }
    // Row index — equidistant in latitude degrees.
    int64_t y = (int64_t)((lat + 90.0) / 180.0 * (double)(etak_LatDivs));
    if (y >= etak_LatDivs) {
        y = etak_LatDivs - 1;
    }
    // Column index within the sinusoidal row.
    int64_t w = rowWidth(y);
    int64_t x = (int64_t)((lon + 180.0) / 360.0 * (double)(w));
    if (x >= w) {
        x = w - 1;
    }
    if (x < 0) {
        x = 0;
    }
    int64_t gridIndex = rowStart(y) + x;
    // Shuffle: mulmod replaces math/big. Same mathematical result.
    int64_t shuffled = mulmod(gridIndex, etak_ShufflePrime, etak_TotalCombos);
    // Decompose into 4 base-3000 digits, most-significant first.
    so_String parts[4] = {0};
    for (so_int i = etak_TotalWords - 1; i >= 0; i--) {
        parts[i] = words[shuffled % etak_DictSize];
        shuffled /= etak_DictSize;
    }
    return (so_R_str_err){.val = so_string_add(so_string_add(so_string_add(so_string_add(so_string_add(so_string_add(parts[0], so_str(".")), parts[1]), so_str(".")), parts[2]), so_str(".")), parts[3]), .err = NULL};
}

// -- errors.go --

// -- geo.go --

// geo.go — spherical Earth navigation primitives.
// All functions return at most two values — fully So-compatible as-is.
// destination returns the point reached by travelling distM metres from
// (lat, lon) on bearing bearingDeg. Returns (lat, lon) as (T1, T2).
static so_R_f64_f64 destination(double lat, double lon, double bearingDeg, double distM) {
    double d = distM / earthRadiusM;
    double brng = bearingDeg * math_Pi / 180;
    double phi1 = lat * math_Pi / 180;
    double lam1 = lon * math_Pi / 180;
    double phi2 = math_Asin(math_Sin(phi1) * math_Cos(d) + math_Cos(phi1) * math_Sin(d) * math_Cos(brng));
    double lam2 = lam1 + math_Atan2(math_Sin(brng) * math_Sin(d) * math_Cos(phi1), math_Cos(d) - math_Sin(phi1) * math_Sin(phi2));
    double outLat = phi2 * 180 / math_Pi;
    double outLon = math_Mod(lam2 * 180 / math_Pi + 540, 360) - 180;
    return (so_R_f64_f64){.val = outLat, .val2 = outLon};
}

// bearingBetween returns the initial compass bearing (0–360°) from A to B.
static double bearingBetween(double lat1, double lon1, double lat2, double lon2) {
    double phi1 = lat1 * math_Pi / 180;
    double phi2 = lat2 * math_Pi / 180;
    double dl = (lon2 - lon1) * math_Pi / 180;
    double x = math_Sin(dl) * math_Cos(phi2);
    double y = math_Cos(phi1) * math_Sin(phi2) - math_Sin(phi1) * math_Cos(phi2) * math_Cos(dl);
    return math_Mod(math_Atan2(x, y) * 180 / math_Pi + 360, 360);
}

// distanceM returns the great-circle distance in metres between two points.
static double distanceM(double lat1, double lon1, double lat2, double lon2) {
    double phi1 = lat1 * math_Pi / 180;
    double phi2 = lat2 * math_Pi / 180;
    double dphi = (lat2 - lat1) * math_Pi / 180;
    double dl = (lon2 - lon1) * math_Pi / 180;
    double a = math_Sin(dphi / 2) * math_Sin(dphi / 2) + math_Cos(phi1) * math_Cos(phi2) * math_Sin(dl / 2) * math_Sin(dl / 2);
    return earthRadiusM * 2 * math_Atan2(math_Sqrt(a), math_Sqrt(1 - a));
}

// -- mulmod.go --

// mulmod computes (a * b) % m without 64-bit integer overflow.
//
// Direct multiplication would overflow int64 when a and b are both large:
// ShufflePrime (1.7e9) * TotalCombos (8.1e13) >> int64 max (9.2e18 would overflow).
// The binary (Russian peasant) method avoids this by doubling a repeatedly,
// taking mod m at each step so intermediates stay bounded by 2*m < 2*8.1e13
// which fits comfortably in int64.
//
// O(log b) iterations — approximately 47 iterations for ShufflePrime.
static int64_t mulmod(int64_t a, int64_t b, int64_t m) {
    int64_t r = 0;
    a = a % m;
    for (; b > 0;) {
        if ((b & 1) != 0) {
            r = (r + a) % m;
        }
        a = (a * 2) % m;
        b >>= 1;
    }
    return r;
}

// -- navigate.go --

// Step returns the address reached by travelling from addr on bearingDeg
// for distance in the given unit.
so_R_str_err etak_Step(so_String addr, double bearingDeg, double distance, so_String unit) {
    if (so_string_eq(unit, so_str(""))) {
        unit = so_str("m");
    }
    so_R_f64_err _res1 = toMetres(distance, unit);
    double distM = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_str_err){.val = so_str(""), .err = err};
    }
    if (bearingDeg < 0 || bearingDeg > 360) {
        return (so_R_str_err){.val = so_str(""), .err = etak_ErrBearingOutOfRange};
    }
    etak_LatLonResult _res2 = etak_Decode(addr);
    etak_LatLon ll = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (so_R_str_err){.val = so_str(""), .err = err};
    }
    so_R_f64_f64 _res3 = destination(ll.Lat, ll.Lon, bearingDeg, distM);
    double lat2 = _res3.val;
    double lon2 = _res3.val2;
    return etak_Encode(lat2, lon2);
}

// Distance returns the great-circle distance between two addresses in the
// given unit.
so_R_f64_err etak_Distance(so_String addr1, so_String addr2, so_String unit) {
    if (so_string_eq(unit, so_str(""))) {
        unit = so_str("m");
    }
    etak_LatLonResult _res1 = etak_Decode(addr1);
    etak_LatLon ll1 = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_f64_err){.val = 0, .err = err};
    }
    etak_LatLonResult _res2 = etak_Decode(addr2);
    etak_LatLon ll2 = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (so_R_f64_err){.val = 0, .err = err};
    }
    return fromMetres(distanceM(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon), unit);
}

// Bearing returns the initial compass bearing (0–360°) from addr1 to addr2.
so_R_f64_err etak_Bearing(so_String addr1, so_String addr2) {
    etak_LatLonResult _res1 = etak_Decode(addr1);
    etak_LatLon ll1 = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_f64_err){.val = 0, .err = err};
    }
    etak_LatLonResult _res2 = etak_Decode(addr2);
    etak_LatLon ll2 = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (so_R_f64_err){.val = 0, .err = err};
    }
    return (so_R_f64_err){.val = bearingBetween(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon), .err = NULL};
}

// Neighbors fills out with the 8 addresses immediately adjacent to addr.
// The caller provides the [8]string output array.
//
// At the geographic poles the cardinal direction across the pole wraps to the
// antipodal longitude in the same polar row. Diagonal directions from the pole
// are taken from the nearest sub-polar row at the antipodal offset.
// A cell is never listed as its own neighbor.
so_Error etak_Neighbors(so_String addr, so_String (*out)[8]) {
    etak_LatLonResult _res1 = etak_Decode(addr);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return err;
    }
    etak_GridPosResult _res2 = decodeToGrid(addr);
    etak_GridPos gp = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return err;
    }
    int64_t y = gp.Y, x = gp.X;
    double lon = ll.Lon;
    int64_t wCurrent = rowWidth(y);
    double cellWidthDeg = 360.0 / (double)(wCurrent);
    bool atNorthPole = y == etak_LatDivs - 1;
    bool atSouthPole = y == 0;
    int64_t dyArr[8] = {+1, +1, 0, -1, -1, -1, 0, +1};
    int64_t dxArr[8] = {0, +1, +1, +1, 0, -1, -1, -1};
    for (so_int dir = 0; dir < 8; dir++) {
        int64_t dy = dyArr[dir];
        int64_t dx = dxArr[dir];
        int64_t ny = 0;
        int64_t nx = 0;
        bool poleDir = (dy == 1 && atNorthPole) || (dy == -1 && atSouthPole);
        if (dy == 0) {
            ny = y;
            nx = wrapX(x + dx, y);
        } else if (!poleDir) {
            ny = clampY(y + dy);
            double lonTarget = lon + (double)(dx) * cellWidthDeg;
            nx = lonToX(lonTarget, ny);
        } else {
            double anti = antiLonFn(lon);
            if (dx == 0) {
                ny = y;
                nx = lonToX(anti, y);
            } else {
                ny = clampY(y - dy);
                double lonTarget = anti + (double)(dx) * cellWidthDeg;
                nx = lonToX(lonTarget, ny);
            }
        }
        so_R_str_err _res3 = encodeFromGrid(ny, nx);
        so_String a = _res3.val;
        so_Error err = _res3.err;
        if (err != NULL) {
            return err;
        }
        (*out)[dir] = a;
    }
    return NULL;
}

static int64_t lonToX(double l, int64_t ny) {
    int64_t wNew = rowWidth(ny);
    int64_t nx = (int64_t)((l + 180.0) / 360.0 * (double)(wNew));
    if (nx < 0) {
        nx = 0;
    }
    if (nx >= wNew) {
        nx = wNew - 1;
    }
    return nx;
}

static double antiLonFn(double l) {
    double a = l + 180;
    if (a > 180) {
        a -= 360;
    }
    return a;
}

// GridStep returns the address reached by moving dNorth rows and dEast cells.
so_R_str_err etak_GridStep(so_String addr, int64_t dNorth, int64_t dEast) {
    etak_LatLonResult _res1 = etak_Decode(addr);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_str_err){.val = so_str(""), .err = err};
    }
    etak_GridPosResult _res2 = decodeToGrid(addr);
    etak_GridPos gp = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (so_R_str_err){.val = so_str(""), .err = err};
    }
    int64_t y = gp.Y;
    int64_t ny = clampY(y + dNorth);
    int64_t nx = 0;
    if (dNorth == 0) {
        nx = wrapX(gp.X + dEast, ny);
    } else {
        int64_t wCurrent = rowWidth(y);
        double cellWidthDeg = 360.0 / (double)(wCurrent);
        double lonTarget = ll.Lon + (double)(dEast) * cellWidthDeg;
        lonTarget = math_Mod(lonTarget + 180, 360) - 180;
        int64_t wNew = rowWidth(ny);
        nx = (int64_t)((lonTarget + 180.0) / 360.0 * (double)(wNew));
        if (nx < 0) {
            nx = 0;
        }
        if (nx >= wNew) {
            nx = wNew - 1;
        }
    }
    return encodeFromGrid(ny, nx);
}

// BoundingBox returns the NW and SE corners of the rectangle containing all
// cells within radius of addr.
// Returns (BBox, error) — struct wraps the two corner strings.
etak_BBoxResult etak_BoundingBox(so_String addr, double radius, so_String unit) {
    if (so_string_eq(unit, so_str(""))) {
        unit = so_str("m");
    }
    so_R_f64_err _res1 = toMetres(radius, unit);
    double radiusM = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (etak_BBoxResult){.val = (etak_BBox){}, .err = err};
    }
    etak_LatLonResult _res2 = etak_Decode(addr);
    etak_LatLon ll = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (etak_BBoxResult){.val = (etak_BBox){}, .err = err};
    }
    so_R_f64_f64 _res3 = destination(ll.Lat, ll.Lon, etak_North, radiusM);
    double latN = _res3.val;
    so_R_f64_f64 _res4 = destination(ll.Lat, ll.Lon, etak_South, radiusM);
    double latS = _res4.val;
    so_R_f64_f64 _res5 = destination(ll.Lat, ll.Lon, etak_East, radiusM);
    double lonE = _res5.val2;
    so_R_f64_f64 _res6 = destination(ll.Lat, ll.Lon, etak_West, radiusM);
    double lonW = _res6.val2;
    so_R_str_err _res7 = etak_Encode(latN, lonW);
    so_String nw = _res7.val;
    err = _res7.err;
    if (err != NULL) {
        return (etak_BBoxResult){.val = (etak_BBox){}, .err = err};
    }
    so_R_str_err _res8 = etak_Encode(latS, lonE);
    so_String se = _res8.val;
    err = _res8.err;
    if (err != NULL) {
        return (etak_BBoxResult){.val = (etak_BBox){}, .err = err};
    }
    return (etak_BBoxResult){.val = (etak_BBox){.NW = nw, .SE = se}, .err = NULL};
}

// CellSize returns the geographic dimensions of the cell at addr.
// Returns (CellInfo, error).
etak_CellInfoResult etak_CellSize(so_String addr) {
    etak_LatLonResult _res1 = etak_Decode(addr);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (etak_CellInfoResult){.val = (etak_CellInfo){}, .err = err};
    }
    double heightM = math_Pi / (double)(etak_LatDivs) * earthRadiusM;
    double phi = ll.Lat * math_Pi / 180;
    int64_t y2 = (int64_t)((ll.Lat + 90.0) / 180.0 * (double)(etak_LatDivs));
    if (y2 >= etak_LatDivs) {
        y2 = etak_LatDivs - 1;
    }
    int64_t w2 = rowWidth(y2);
    double widthM = 2 * math_Pi * earthRadiusM * math_Abs(math_Cos(phi)) / (double)(w2);
    return (etak_CellInfoResult){.val = (etak_CellInfo){.Address = addr, .Lat = ll.Lat, .Lon = ll.Lon, .WidthM = widthM, .HeightM = heightM, .AreaM2 = widthM * heightM}, .err = NULL};
}

// Interpolate returns n evenly-spaced addresses along the great-circle from
// addr1 to addr2, including both endpoints. n must be >= 2.
so_R_slice_err etak_Interpolate(so_String addr1, so_String addr2, so_int n) {
    if (n < 2) {
        return (so_R_slice_err){.val = NULL, .err = etak_ErrInterpolateCount};
    }
    etak_LatLonResult _res1 = etak_Decode(addr1);
    etak_LatLon ll1 = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_slice_err){.val = NULL, .err = err};
    }
    etak_LatLonResult _res2 = etak_Decode(addr2);
    etak_LatLon ll2 = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (so_R_slice_err){.val = NULL, .err = err};
    }
    double totalM = distanceM(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon);
    double brng = bearingBetween(ll1.Lat, ll1.Lon, ll2.Lat, ll2.Lon);
    so_Slice results = so_make_slice(so_String, n, n);
    for (so_int i = 0; i < n; i++) {
        double frac = (double)(i) / (double)(n - 1);
        so_R_f64_f64 _res3 = destination(ll1.Lat, ll1.Lon, brng, totalM * frac);
        double lat = _res3.val;
        double lon = _res3.val2;
        so_R_str_err _res4 = etak_Encode(lat, lon);
        so_String a = _res4.val;
        so_Error err = _res4.err;
        if (err != NULL) {
            return (so_R_slice_err){.val = NULL, .err = err};
        }
        so_at(so_String, results, i) = a;
    }
    return (so_R_slice_err){.val = results, .err = NULL};
}

// Nav returns the N/S and E/W components (in metres) of the route from addr1 to addr2.
etak_NavResultResult etak_Nav(so_String addr1, so_String addr2) {
    etak_LatLonResult _res1 = etak_Decode(addr1);
    etak_LatLon ll1 = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (etak_NavResultResult){.val = (etak_NavResult){}, .err = err};
    }
    etak_LatLonResult _res2 = etak_Decode(addr2);
    etak_LatLon ll2 = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (etak_NavResultResult){.val = (etak_NavResult){}, .err = err};
    }
    double phi1 = ll1.Lat * math_Pi / 180;
    double phi2 = ll2.Lat * math_Pi / 180;
    double dl = (ll2.Lon - ll1.Lon) * math_Pi / 180;
    double x = math_Sin(dl) * math_Cos(phi2);
    double y = math_Cos(phi1) * math_Sin(phi2) - math_Sin(phi1) * math_Cos(phi2) * math_Cos(dl);
    double bearing = math_Atan2(x, y);
    double dphi = (ll2.Lat - ll1.Lat) * math_Pi / 180;
    double a = math_Sin(dphi / 2) * math_Sin(dphi / 2) + math_Cos(phi1) * math_Cos(phi2) * math_Sin(dl / 2) * math_Sin(dl / 2);
    double dist = earthRadiusM * 2 * math_Atan2(math_Sqrt(a), math_Sqrt(1 - a));
    return (etak_NavResultResult){.val = (etak_NavResult){.NSMetres = dist * math_Cos(bearing), .EWMetres = dist * math_Sin(bearing)}, .err = NULL};
}

// -- pluscode.go --

// olcStrip removes all '+' characters from s.
// Replaces strings.ReplaceAll which is not available in So.
static so_String olcStrip(so_String s) {
    // Count non-'+' bytes to build the result.
    so_int n = 0;
    for (so_int i = 0; i < so_len(s); i++) {
        if (so_at(so_byte, s, i) != '+') {
            n++;
        }
    }
    if (n == so_len(s)) {
        // no '+' present, return as-is
        return s;
    }
    so_Slice buf = so_make_slice(so_byte, n, n);
    so_int j = 0;
    for (so_int i = 0; i < so_len(s); i++) {
        if (so_at(so_byte, s, i) != '+') {
            so_at(so_byte, buf, j) = so_at(so_byte, s, i);
            j++;
        }
    }
    return so_bytes_string(buf);
}

// LatLonToPlusCode encodes lat/lon to a full 10-character Plus Code.
so_R_str_err etak_LatLonToPlusCode(double lat, double lon) {
    if (lat < -90 || lat > 90) {
        return (so_R_str_err){.val = so_str(""), .err = etak_ErrLatOutOfRange};
    }
    if (lon < -180 || lon > 180) {
        return (so_R_str_err){.val = so_str(""), .err = etak_ErrLonOutOfRange};
    }
    if (lat >= 90) {
        lat = 89.9999999;
    }
    lat += 90.0;
    lon += 180.0;
    so_byte buf[11] = {0};
    so_int pos = 0;
    for (so_int i = 0; i < 5; i++) {
        double res = olcPairResolutions[i];
        buf[pos] = so_at(so_byte, olcAlphabet, (so_int)(lat / res) % olcBase);
        pos++;
        buf[pos] = so_at(so_byte, olcAlphabet, (so_int)(lon / res) % olcBase);
        pos++;
        if (i == 3) {
            buf[pos] = '+';
            pos++;
        }
    }
    return (so_R_str_err){.val = so_bytes_string(so_array_slice(so_byte, buf, 0, 11, 11)), .err = NULL};
}

// PlusCodeToLatLon decodes a 10-character Plus Code to lat/lon.
// Returns (LatLon, error) — struct wraps the two float64 values.
etak_LatLonResult etak_PlusCodeToLatLon(so_String code) {
    code = strings_ToUpper(strings_TrimSpace(code));
    so_String clean = olcStrip(code);
    if (so_len(clean) != 10) {
        return (etak_LatLonResult){.val = (etak_LatLon){}, .err = etak_ErrInvalidPlusCode};
    }
    for (so_int i = 0; i < so_len(clean); i++) {
        if (strings_IndexByte(olcAlphabet, so_at(so_byte, clean, i)) < 0) {
            return (etak_LatLonResult){.val = (etak_LatLon){}, .err = etak_ErrInvalidPlusCode};
        }
    }
    double latVal = 0.0;
    double lonVal = 0.0;
    double res = 0;
    for (so_int i = 0; i < 5; i++) {
        double res2 = olcPairResolutions[i];
        res = res2;
        latVal += (double)(strings_IndexByte(olcAlphabet, so_at(so_byte, clean, i * 2))) * res;
        lonVal += (double)(strings_IndexByte(olcAlphabet, so_at(so_byte, clean, i * 2 + 1))) * res;
    }
    return (etak_LatLonResult){.val = (etak_LatLon){.Lat = latVal + res / 2 - 90.0, .Lon = lonVal + res / 2 - 180.0}, .err = NULL};
}

// AddressToPlusCode converts an etak address to a Plus Code.
so_R_str_err etak_AddressToPlusCode(so_String addr) {
    etak_LatLonResult _res1 = etak_Decode(addr);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_str_err){.val = so_str(""), .err = err};
    }
    return etak_LatLonToPlusCode(ll.Lat, ll.Lon);
}

// PlusCodeToAddress converts a Plus Code to an etak address.
so_R_str_err etak_PlusCodeToAddress(so_String code) {
    etak_LatLonResult _res1 = etak_PlusCodeToLatLon(code);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_str_err){.val = so_str(""), .err = err};
    }
    return etak_Encode(ll.Lat, ll.Lon);
}

// IsPlusCode reports whether s looks like a valid Plus Code.
bool etak_IsPlusCode(so_String s) {
    s = strings_ToUpper(strings_TrimSpace(s));
    if (!strings_Contains(s, so_str("+"))) {
        return false;
    }
    so_String clean = olcStrip(s);
    if (so_len(clean) < 4 || so_len(clean) > 11) {
        return false;
    }
    for (so_int i = 0; i < so_len(clean); i++) {
        if (strings_IndexByte(olcAlphabet, so_at(so_byte, clean, i)) < 0) {
            return false;
        }
    }
    return true;
}

// -- types.go --

// -- units.go --

// units.go — distance unit conversion.
// switch is not supported in So; replaced with if/else if chains.
static so_R_f64_err toMetres(double value, so_String unit) {
    so_R_f64_err _res1 = unitFactor(unit);
    double f = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_f64_err){.val = 0, .err = err};
    }
    return (so_R_f64_err){.val = value * f, .err = NULL};
}

static so_R_f64_err fromMetres(double metres, so_String unit) {
    so_R_f64_err _res1 = unitFactor(unit);
    double f = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_f64_err){.val = 0, .err = err};
    }
    return (so_R_f64_err){.val = metres / f, .err = NULL};
}

// unitFactor returns the conversion factor from unit to metres.
// Uses if/else if instead of switch — switch is not supported in So.
static so_R_f64_err unitFactor(so_String unit) {
    so_String u = strings_ToLower(strings_TrimSpace(unit));
    if (so_string_eq(u, so_str("m")) || so_string_eq(u, so_str("meter")) || so_string_eq(u, so_str("metre")) || so_string_eq(u, so_str("meters")) || so_string_eq(u, so_str("metres"))) {
        return (so_R_f64_err){.val = 1, .err = NULL};
    }
    if (so_string_eq(u, so_str("km")) || so_string_eq(u, so_str("kilometer")) || so_string_eq(u, so_str("kilometre")) || so_string_eq(u, so_str("kilometers")) || so_string_eq(u, so_str("kilometres"))) {
        return (so_R_f64_err){.val = 1000, .err = NULL};
    }
    if (so_string_eq(u, so_str("ft")) || so_string_eq(u, so_str("foot")) || so_string_eq(u, so_str("feet"))) {
        return (so_R_f64_err){.val = 0.3048, .err = NULL};
    }
    if (so_string_eq(u, so_str("yd")) || so_string_eq(u, so_str("yard")) || so_string_eq(u, so_str("yards"))) {
        return (so_R_f64_err){.val = 0.9144, .err = NULL};
    }
    if (so_string_eq(u, so_str("mi")) || so_string_eq(u, so_str("mile")) || so_string_eq(u, so_str("miles"))) {
        return (so_R_f64_err){.val = 1609.344, .err = NULL};
    }
    if (so_string_eq(u, so_str("nm")) || so_string_eq(u, so_str("nmi")) || so_string_eq(u, so_str("nauticalmile")) || so_string_eq(u, so_str("nauticalmiles"))) {
        return (so_R_f64_err){.val = 1852, .err = NULL};
    }
    return (so_R_f64_err){.val = 0, .err = etak_ErrUnknownUnit};
}

// -- utm.go --

// meridionalArc computes the meridional arc from equator to phi (radians).
static double meridionalArc(double phi) {
    double e2 = wgs84E2;
    return wgs84A * ((1 - e2 / 4 - 3 * e2 * e2 / 64 - 5 * e2 * e2 * e2 / 256) * phi - (3 * e2 / 8 + 3 * e2 * e2 / 32 + 45 * e2 * e2 * e2 / 1024) * math_Sin(2 * phi) + (15 * e2 * e2 / 256 + 45 * e2 * e2 * e2 / 1024) * math_Sin(4 * phi) - (35 * e2 * e2 * e2 / 3072) * math_Sin(6 * phi));
}

// LatLonToUTM converts WGS84 lat/lon to UTM.
// Returns (UTMCoord, error).
etak_UTMCoordResult etak_LatLonToUTM(double lat, double lon) {
    if (lat < -80 || lat > 84) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMOutOfRange};
    }
    if (lon < -180 || lon > 180) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrLonOutOfRange};
    }
    int64_t zone = (int64_t)((lon + 180) / 6) + 1;
    double lon0 = (double)(6 * (zone - 1) - 180 + 3) * math_Pi / 180;
    double phi = lat * math_Pi / 180;
    double dLambda = lon * math_Pi / 180 - lon0;
    double sinPhi = math_Sin(phi);
    double cosPhi = math_Cos(phi);
    double tanPhi = math_Tan(phi);
    double N = wgs84A / math_Sqrt(1 - wgs84E2 * sinPhi * sinPhi);
    double T = tanPhi * tanPhi;
    double C = wgs84EP2 * cosPhi * cosPhi;
    double A = cosPhi * dLambda;
    double M = meridionalArc(phi);
    double easting = utmK0 * N * (A + (1 - T + C) * A * A * A / 6 + (5 - 18 * T + T * T + 72 * C - 58 * wgs84EP2) * A * A * A * A * A / 120) + utmE0;
    double northing = utmK0 * (M + N * tanPhi * (A * A / 2 + (5 - T + 9 * C + 4 * C * C) * A * A * A * A / 24 + (61 - 58 * T + T * T + 600 * C - 330 * wgs84EP2) * A * A * A * A * A * A / 720));
    so_byte hemi = (so_byte)('N');
    if (lat < 0) {
        northing += utmN0S;
        hemi = 'S';
    }
    return (etak_UTMCoordResult){.val = (etak_UTMCoord){.Zone = zone, .Hemisphere = hemi, .Easting = easting, .Northing = northing}, .err = NULL};
}

// UTMToLatLon converts a UTM coordinate to WGS84 lat/lon.
// Returns (LatLon, error) — struct replaces the 3-value (float64, float64, error) return.
etak_LatLonResult etak_UTMToLatLon(etak_UTMCoord u) {
    if (u.Zone < 1 || u.Zone > 60) {
        return (etak_LatLonResult){.val = (etak_LatLon){}, .err = etak_ErrUTMParse};
    }
    double lon0 = (double)(6 * (u.Zone - 1) - 180 + 3) * math_Pi / 180;
    double x = u.Easting - utmE0;
    double y = u.Northing;
    if (u.Hemisphere == 'S' || u.Hemisphere == 's') {
        y -= utmN0S;
    }
    double M = y / utmK0;
    double mu = M / (wgs84A * (1 - wgs84E2 / 4 - 3 * wgs84E2 * wgs84E2 / 64 - 5 * wgs84E2 * wgs84E2 * wgs84E2 / 256));
    double e1 = (1 - math_Sqrt(1 - wgs84E2)) / (1 + math_Sqrt(1 - wgs84E2));
    double phi1 = mu + (3 * e1 / 2 - 27 * e1 * e1 * e1 / 32) * math_Sin(2 * mu) + (21 * e1 * e1 / 16 - 55 * e1 * e1 * e1 * e1 / 32) * math_Sin(4 * mu) + (151 * e1 * e1 * e1 / 96) * math_Sin(6 * mu) + (1097 * e1 * e1 * e1 * e1 / 512) * math_Sin(8 * mu);
    double N1 = wgs84A / math_Sqrt(1 - wgs84E2 * math_Sin(phi1) * math_Sin(phi1));
    double T1 = math_Tan(phi1) * math_Tan(phi1);
    double C1 = wgs84EP2 * math_Cos(phi1) * math_Cos(phi1);
    double R1 = wgs84A * (1 - wgs84E2) / math_Pow(1 - wgs84E2 * math_Sin(phi1) * math_Sin(phi1), 1.5);
    double D = x / (N1 * utmK0);
    double phi = phi1 - (N1 * math_Tan(phi1) / R1) * (D * D / 2 - (5 + 3 * T1 + 10 * C1 - 4 * C1 * C1 - 9 * wgs84EP2) * D * D * D * D / 24 + (61 + 90 * T1 + 298 * C1 + 45 * T1 * T1 - 252 * wgs84EP2 - 3 * C1 * C1) * D * D * D * D * D * D / 720);
    double lambda = lon0 + (D - (1 + 2 * T1 + C1) * D * D * D / 6 + (5 - 2 * C1 + 28 * T1 - 3 * C1 * C1 + 8 * wgs84EP2 + 24 * T1 * T1) * D * D * D * D * D / 120) / math_Cos(phi1);
    return (etak_LatLonResult){.val = (etak_LatLon){.Lat = phi * 180 / math_Pi, .Lon = lambda * 180 / math_Pi}, .err = NULL};
}

// ParseUTM parses a UTM string without regexp.
// Accepts: "18N 583959E 4507351N", "18N 583959 4507351", "18 N 583959.5 4507351"
etak_UTMCoordResult etak_ParseUTM(so_String s) {
    s = strings_TrimSpace(s);
    // Consume zone digits.
    so_int i = 0;
    for (; i < so_len(s) && so_at(so_byte, s, i) >= '0' && so_at(so_byte, s, i) <= '9';) {
        i++;
    }
    if (i == 0 || i > 2) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    so_R_i64_err _res1 = strconv_ParseInt(so_string_slice(s, 0, i), 10, 64);
    int64_t zone = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL || zone < 1 || zone > 60) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    s = strings_TrimSpace(so_string_slice(s, i, s.len));
    // Consume hemisphere letter.
    if (so_len(s) == 0) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    so_byte hemi = so_at(so_byte, s, 0);
    if (hemi != 'N' && hemi != 'S' && hemi != 'n' && hemi != 's') {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    if (hemi >= 'a') {
        hemi -= 32;
    }
    s = strings_TrimSpace(so_string_slice(s, 1, s.len));
    // Consume easting.
    so_int j = 0;
    for (; j < so_len(s) && (so_at(so_byte, s, j) == '.' || (so_at(so_byte, s, j) >= '0' && so_at(so_byte, s, j) <= '9'));) {
        j++;
    }
    if (j == 0) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    so_R_f64_err _res2 = strconv_ParseFloat(so_string_slice(s, 0, j), 64);
    double easting = _res2.val;
    err = _res2.err;
    if (err != NULL) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    s = strings_TrimSpace(so_string_slice(s, j, s.len));
    if (so_len(s) > 0 && (so_at(so_byte, s, 0) == 'E' || so_at(so_byte, s, 0) == 'e')) {
        s = strings_TrimSpace(so_string_slice(s, 1, s.len));
    }
    // Consume northing.
    so_int k = 0;
    for (; k < so_len(s) && (so_at(so_byte, s, k) == '.' || (so_at(so_byte, s, k) >= '0' && so_at(so_byte, s, k) <= '9'));) {
        k++;
    }
    if (k == 0) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    so_R_f64_err _res3 = strconv_ParseFloat(so_string_slice(s, 0, k), 64);
    double northing = _res3.val;
    err = _res3.err;
    if (err != NULL) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = etak_ErrUTMParse};
    }
    return (etak_UTMCoordResult){.val = (etak_UTMCoord){.Zone = zone, .Hemisphere = hemi, .Easting = easting, .Northing = northing}, .err = NULL};
}

// IsUTM reports whether s looks like a UTM coordinate string.
bool etak_IsUTM(so_String s) {
    etak_UTMCoordResult _res1 = etak_ParseUTM(s);
    so_Error err = _res1.err;
    return err == NULL;
}

// AddressToUTM converts an etak address to UTM.
etak_UTMCoordResult etak_AddressToUTM(so_String addr) {
    etak_LatLonResult _res1 = etak_Decode(addr);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (etak_UTMCoordResult){.val = (etak_UTMCoord){}, .err = err};
    }
    return etak_LatLonToUTM(ll.Lat, ll.Lon);
}

// UTMToAddress converts a UTM coordinate to an etak address.
so_R_str_err etak_UTMToAddress(etak_UTMCoord u) {
    etak_LatLonResult _res1 = etak_UTMToLatLon(u);
    etak_LatLon ll = _res1.val;
    so_Error err = _res1.err;
    if (err != NULL) {
        return (so_R_str_err){.val = so_str(""), .err = err};
    }
    return etak_Encode(ll.Lat, ll.Lon);
}

// -- words.go --
