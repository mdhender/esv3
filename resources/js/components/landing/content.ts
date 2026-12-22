export interface StatusRow {
    label: string;
    value: string;
    tone?: 'good' | 'bad';
}

export interface StoryItem {
    title: string;
    text: string;
}

export interface StorySection {
    heading: string;
    paragraphs: string[];
    items?: StoryItem[];
    ordered?: boolean;
}

export interface LandingContent {
    description: string;
    headline: string;
    lede: string[];
    status: { title: string; rows: StatusRow[] };
    sections: StorySection[];
    closing: { heading: string; text: string };
}

export interface LandingArt {
    hero: { src: string; alt: string };
    scene: { src: string; alt: string };
    sceneSection: string;
}

export const VARIANTS = ['1', '1a', '1b', '2', '2a', '2b', '3', '3a', '3b', '4', '4a', '4b'] as const;

export type VariantName = (typeof VARIANTS)[number];

export const GAME_SUMMARY =
    'Epimethean Skies is a turn-based strategy game you play in your browser, against other people, at a pace that leaves time to think.';

export const TURN_STEPS: StoryItem[] = [
    { title: 'Read your report', text: 'See where your people, supplies and industry stand after the last turn.' },
    {
        title: 'Write your orders',
        text: 'Work out your next move on your own schedule, then submit it before the turn closes.',
    },
    { title: 'The turn runs', text: 'The Gamemaster resolves every player’s orders together, and new reports go out.' },
];

export const ACCESS = {
    heading: 'Accounts are by invitation',
    text: 'Public registration is closed. An administrator sends you a personal registration link. Once you have an account, you can join a game before it starts or accept an invitation from a Gamemaster.',
};

export const AWAKENING: LandingContent = {
    description:
        'You wake decades late aboard a dying colony ship, above a world whose first settlers are gone. A turn-based strategy game.',
    headline: 'The klaxons wake you.',
    lede: [
        'Red lights flash through the life-support bay, and smoke hangs beneath the ceiling. The chronometers say you have been asleep for decades. The voyage was supposed to take months.',
        'Around you the pods are opening one by one. Thousands of people are waking up sick, confused and frightened, and they are looking to you.',
    ],
    status: {
        title: 'Damage report',
        rows: [
            { label: 'Main engines', value: 'Burned out', tone: 'bad' },
            { label: 'Power', value: 'Failing through half the ship', tone: 'bad' },
            { label: 'Repair systems', value: 'Answering one command in three', tone: 'bad' },
            { label: 'Planned voyage', value: 'Months' },
            { label: 'Time in suspension', value: 'Decades', tone: 'bad' },
            { label: 'Colonists', value: 'Thousands, awake', tone: 'good' },
        ],
    },
    sections: [
        {
            heading: 'No one remembers the arrival',
            paragraphs: [
                'Some of your people remember climbing into the pods. Some remember the launch. The engines burned out at some point after that, with nobody awake to see it happen.',
                'You crossed the stars aboard technology your people took for granted. The machines built to maintain the other machines are now beyond repair themselves. Your engineers still know how all of it worked, but they no longer have the tools to make it work again.',
            ],
        },
        {
            heading: 'Then the planetary scans come back',
            paragraphs: [
                'Someone has been here. Advance expeditions reached the planet years before you. They opened mines in the hills, raised factories beside the rivers, cleared fields for farms and filled depots with fuel, food and metals.',
                'You hail them, and no voice answers. No ship rises to meet you. On the night side, no lights mark a settlement. They prepared a world for you, and then they vanished.',
            ],
        },
        {
            heading: 'There will be time to ask why. First, you have to survive.',
            paragraphs: ['The ship is dying in orbit. These are the first things your people need from you.'],
            ordered: true,
            items: [
                {
                    title: 'Get them to the ground',
                    text: 'Choose where thousands of colonists will settle, while the ship can still support them.',
                },
                {
                    title: 'Keep them alive',
                    text: 'Feed them and house them, starting with whatever the expeditions left in the depots.',
                },
                {
                    title: 'Put them to work',
                    text: 'Decide which abandoned mines and factories to bring back first. You cannot run them all.',
                },
                {
                    title: 'Decide what happens to the ship',
                    text: 'It will never carry you home. Cut apart, it could keep the colony going for years.',
                },
            ],
        },
    ],
    closing: {
        heading: 'What happens next is up to you',
        text: 'You have one damaged ship, one silent world and a colony waiting for your orders.',
    },
};

export const VANISHED: LandingContent = {
    description:
        'The advance expeditions built mines, farms and factories for your colony, then disappeared. A turn-based strategy game.',
    headline: 'They built you a world. Then they vanished.',
    lede: [
        'The advance expeditions had years to prepare this planet for your colony ship. The mines are dug, the factories are standing and the depots are full.',
        'You have arrived decades late, and there is nobody here to greet you.',
    ],
    status: {
        title: 'Surface scan',
        rows: [
            { label: 'Mines', value: 'Found', tone: 'good' },
            { label: 'Factories', value: 'Found', tone: 'good' },
            { label: 'Farmland', value: 'Found', tone: 'good' },
            { label: 'Supply depots', value: 'Found, stocked', tone: 'good' },
            { label: 'Transmissions', value: 'None', tone: 'bad' },
            { label: 'Ships', value: 'None', tone: 'bad' },
            { label: 'People', value: 'None', tone: 'bad' },
        ],
    },
    sections: [
        {
            heading: 'Their work remains',
            paragraphs: ['Everything the expeditions were sent to build is where your scans said it would be.'],
            items: [
                { title: 'Mines in the hills', text: 'Opened to feed an industry that was meant to be yours.' },
                {
                    title: 'Factories beside the rivers',
                    text: 'Raised for workers who were still asleep, light-years away.',
                },
                { title: 'Cleared fields', text: 'Ready for the farms that would feed thousands of new arrivals.' },
                { title: 'Full depots', text: 'Fuel, food, metals, machinery and supplies, stored and left behind.' },
            ],
        },
        {
            heading: 'They do not',
            paragraphs: [
                'There are no lights on the surface and no ships in orbit. Nobody left a warning, or if they did, you have not found it.',
                'You have inherited their resources, their silence, and whatever happened to them.',
            ],
        },
        {
            heading: 'You can’t leave, and you can’t wait for answers',
            paragraphs: [
                'Your own ship is finished. Its engines burned out during the voyage, its power is failing, and thousands of colonists have to be on the ground before it dies.',
                'So you will move into a missing expedition’s buildings, eat from its stores and work its mines. Every crew you send to look for the missing is a crew that is not building shelter. You decide how much the truth is worth, and when you can afford it.',
            ],
        },
        {
            heading: 'You may not be alone in this cluster',
            paragraphs: [
                'Others came here before you. Some of them may have survived. Some may be standing in empty settlements of their own, making the same decisions you are making now.',
            ],
        },
    ],
    closing: {
        heading: 'There will be time to ask why',
        text: 'First, keep your people alive in the place where the last ones disappeared.',
    },
};

export const SALVAGE: LandingContent = {
    description:
        'Thousands of colonists, a dying ship and never enough to go around. A turn-based strategy game about what to build and what to give up.',
    headline: 'Will you cut apart the ship that brought you here?',
    lede: [
        'Its engines are burned out and it will never carry you home. But its hull could become buildings and its machinery could become workshops.',
        'Thousands of colonists need a place to live. What you cut up now, you will not have later.',
    ],
    status: {
        title: 'What the ship could give you',
        rows: [
            { label: 'Hull', value: 'Buildings', tone: 'good' },
            { label: 'Machinery', value: 'Workshops', tone: 'good' },
            { label: 'Cables, reactors, computers', value: 'Years of spare parts', tone: 'good' },
            { label: 'Stores', value: 'Time', tone: 'good' },
            { label: 'Main engines', value: 'Burned out', tone: 'bad' },
            { label: 'A way home', value: 'None', tone: 'bad' },
        ],
    },
    sections: [
        {
            heading: 'You have a head start, and it isn’t enough',
            paragraphs: [
                'Advance expeditions reached this planet years before you. They left mines, factories, farmland and stocked depots, and then they disappeared.',
                'Their installations can give you a beginning. You are still short of machinery, fuel, skilled labor and transport, so whatever you put into one site has to come from another.',
            ],
        },
        {
            heading: 'Every choice closes another door',
            paragraphs: ['Your colonists are waiting for answers to questions like these.'],
            items: [
                {
                    title: 'Where do your people settle?',
                    text: 'The mines are in the hills and the factories are by the rivers. Settle near one, and you will need transport to reach the other.',
                },
                {
                    title: 'Which mines matter most?',
                    text: 'Some are worth more than others. Pick wrong, and your factories run short of the one metal they need.',
                },
                {
                    title: 'Which factories have to wait?',
                    text: 'You do not have the skilled workers to run them all. An idle factory might be worth more as salvage.',
                },
                {
                    title: 'What do you refuse to give up?',
                    text: 'The ship holds technology you can no longer build. You can strip it for parts today or protect it for a day that may never come.',
                },
            ],
        },
        {
            heading: 'Your orders, your consequences',
            paragraphs: [
                'You decide what to build, what to mine, what to salvage and what to sacrifice. Then the turn runs, and you find out what it cost.',
                'Get enough of it right and you may one day build ships again. Others came to this cluster too, and they may be working through the same problems faster than you.',
            ],
        },
    ],
    closing: {
        heading: 'What would you sacrifice first?',
        text: 'The ship is failing, the depots will not last forever, and your people need an answer this turn.',
    },
};

export const RETURN_TO_SPACE: LandingContent = {
    description:
        'Lead a stranded colony from survival back to spaceflight, in a cluster you may not have to yourself. A turn-based strategy game.',
    headline: 'Your people crossed the stars once. Get them back there.',
    lede: [
        'You begin with a crippled colony ship, a silent planet and thousands of people to keep alive. The technology that brought you here is failing, and you cannot replace it.',
        'Rebuild your industry from what is left, and you may build ships again. You may not be the only one trying.',
    ],
    status: {
        title: 'Where you stand',
        rows: [
            { label: 'Colonists', value: 'Thousands' },
            { label: 'Worlds', value: 'One, silent' },
            { label: 'Ships', value: 'One, dying in orbit', tone: 'bad' },
            { label: 'Industry', value: 'Abandoned by someone else' },
            { label: 'Starflight', value: 'Lost', tone: 'bad' },
            { label: 'Other survivors', value: 'Unknown' },
        ],
    },
    sections: [
        {
            heading: 'From a dying ship to a new civilization',
            paragraphs: ['Your colony has a long way to climb, and it starts with getting through the first turns.'],
            ordered: true,
            items: [
                {
                    title: 'Survive',
                    text: 'Land your colonists, feed them and house them before the ship gives out.',
                },
                {
                    title: 'Rebuild',
                    text: 'Reopen abandoned mines and factories, salvage the ship, and turn the wreckage into working industry.',
                },
                {
                    title: 'Explore',
                    text: 'Send people out into a world whose first settlers have disappeared.',
                },
                {
                    title: 'Return to space',
                    text: 'Build ships of your own, and find out who else is in the cluster.',
                },
            ],
        },
        {
            heading: 'You remember how. You’ve lost the means.',
            paragraphs: [
                'Your people still have the knowledge that took them between the stars. What they lack is the tools, and the machines that made those tools.',
                'Getting them back means mines feeding factories, factories building machinery, and enough food and labor to keep all of it running. You will build that chain one link at a time.',
            ],
        },
        {
            heading: 'Someone started before you',
            paragraphs: [
                'Advance expeditions prepared this planet for your arrival. They left mines, factories, farms and full depots, and no trace of themselves. Their work gives you a foundation. Their absence is a warning you cannot read yet.',
            ],
        },
        {
            heading: 'Someone else may still be out there',
            paragraphs: [
                'Yours was not the only expedition to this cluster. Others may have survived, and they may be rebuilding too.',
                'When your first new ship leaves orbit, you may meet them as neighbors, partners or enemies. It will help to have arrived strong.',
            ],
        },
    ],
    closing: {
        heading: 'It starts with one colony',
        text: 'Lead your people from survival toward a new civilization among the stars.',
    },
};
