import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import test from 'node:test';

// The names in https://cdn.blacklink.net/blacklink-icons.js 1.2.0. A name it
// doesn't have shows up as an empty space, which is easy to miss.
const LIBRARY = new Set(
	`Accessibility Aero AirPlay Alba Analytics Announcement AppleDesktop Ara ArrowRight At Backpack Battery
	BatteryCharge Beaker BeakerAlt Bell BellRinger Bird Blacklink BlacklinkEnterprise BlacklinkLogo
	BlacklinkWordmark Blocks Bolt Book Bookworm Brush Bug Bulb Bus Calculator Calendar Camera Campus Card Cat
	Cellular Certificate Check CheckCircle ChevronDown ChevronsDown Classroom Clique Clock Cloud Code CodeBlock
	Coin Commit Connect Container Copy CPU Cyclone Desktop Dial District Document Dog Dollar Download DragHandle
	Droplet Earbuds Edit Employee Encrypted EncryptedUser Error Ethernet Exit Eye EyeOff Filter Fingerprint Fire
	Fish Focus Folder Football ForkAndSpoon Forms Git Globe Google GradCap Grade Happy Headphones HeavyRain Helix
	Help Home Homework Hourglass ID Information Key Keyboard Keys Laptop Legal Link Linux List Lock Mac MacBook
	MadHatter Mail Map Medal Menu Merge Message Messages MicOff Microphone Minus MoreHorizontal MoreVertical
	Motion Music Notifications NotificationsOff NotificationUrgent OIDC OpenBook Organization
	OrganizationManagement Package Paperclip Parent Passkey Pause PausePlay Pencil Pet Phone Picture Pin Play Plus
	Preferences Printer Private PullRequest Puzzle QRCode QuickLaunch Quiz Radio RadioTower Rain RainAlt RAM
	Reading Redo Refresh Reply Robot Sad SAML School Script Search Send Server Settings Share Shield Skip SkipBack
	Smile Snow Sort Speaker Speedometer Stack Stickies Stratus Student Sun Terminal Thermometer ThumbsDown
	ThumbsUp Thunderstorm Translate Trash Trophy Trust TwoFA Undo Union Unlock Upload User UserAlert UserCheck
	UserMinus Users Verified Volume Warning WiFi Wind Windows Wrench X iPhone AI Bookmark Cart Champagne Chef
	CircleSlash Coffee Compass Crown Cursor Drizzle Earth ExternalLink Flag Gift Grid HandPointer Heart HeartPulse
	Leaf Magic Math Maximize MCP Minimize Moon MostlyCloudy News PartlyCloudy Paw Percent Rocket Save Schedule
	ServerDash Shirt Star Store StopCircle Stopwatch Suite Target Tour TV Umbrella UserPlus VolumeOff VolumeSoft
	Apple Briefcase Clipboard ShieldCheck Sidebar Hammer NoConnection Palette Pro AlertCircle AlertOctagon Missing
	Activity Layout UsersConfigure Food Roster ZoomIn ZoomOut BlacklinkLogoGen1 BlacklinkLogoGen2 Happy HeavyRain
	PausePlay`.split(/\s+/),
);

const src = new URL('../src/', import.meta.url);
const read = (file) => readFileSync(new URL(file, src), 'utf8');

test('every icon the app names can be drawn', () => {
	const standIns = [...read('lib/Icon.svelte').matchAll(/^\t\t(\w+): \['(\w+)', -?\d+\]/gm)];
	assert.ok(standIns.length);
	for (const [, name, real] of standIns) assert.ok(LIBRARY.has(real), `${name} is drawn with ${real}`);
	const known = new Set([...LIBRARY, ...standIns.map((m) => m[1])]);

	let seen = 0;
	for (const file of readdirSync(src, { recursive: true }).filter((f) => /\.(svelte|js)$/.test(f))) {
		const text = read(file);
		const names = [...text.matchAll(/icon: '(\w+)'/g), ...text.matchAll(/<Icon name="(\w+)"/g)].map((m) => m[1]);
		for (const [, expression] of text.matchAll(/<Icon name=\{([^}]*)\}/g)) {
			names.push(...[...expression.matchAll(/'([A-Z]\w*)'/g)].map((m) => m[1]));
		}
		for (const name of names) assert.ok(known.has(name), `${file} uses ${name}`);
		seen += names.length;
	}
	assert.ok(seen > 100, `found only ${seen} icons`);
});
