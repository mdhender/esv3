import hero from '../../../images/landing/deco-salvage.webp';
import scene from '../../../images/landing/deco-commander.webp';
import { SALVAGE, type LandingArt } from '../../components/landing/content';
import { DecoLanding } from '../../components/landing/DecoLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'Cranes lift plates from a half-dismantled colony ship as workers cut through its hull.',
    },
    scene: {
        src: scene,
        alt: 'A commander rests his hand on a brass lever, with a factory on one side and a mine on the other.',
    },
    sceneSection: 'Your orders, your consequences',
};

export default function Variant3b() {
    return <DecoLanding variant="3b" content={SALVAGE} art={ART} />;
}
