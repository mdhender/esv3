import hero from '../../../images/landing/deco-derelict.webp';
import scene from '../../../images/landing/deco-silent-town.webp';
import { AWAKENING, type LandingArt } from '../../components/landing/content';
import { DecoLanding } from '../../components/landing/DecoLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'A vast bronze colony ship lists in orbit, engines dark and hull torn, a red alarm beacon sweeping the sky.',
    },
    scene: {
        src: scene,
        alt: 'Three explorers look across a river at an abandoned Art Deco factory town and the mines above it.',
    },
    sceneSection: 'Then the planetary scans come back',
};

export default function Variant1b() {
    return <DecoLanding variant="1b" content={AWAKENING} art={ART} />;
}
