import hero from '../../../images/landing/deco-empty-boulevard.webp';
import scene from '../../../images/landing/deco-empty-chair.webp';
import { VANISHED, type LandingArt } from '../../components/landing/content';
import { DecoLanding } from '../../components/landing/DecoLanding';

const ART: LandingArt = {
    hero: {
        src: hero,
        alt: 'A lone explorer walks up a deserted Art Deco boulevard toward a dark, empty tower.',
    },
    scene: {
        src: scene,
        alt: 'A flying helmet, a radio and a cold cup sit on a desk beside an empty chair.',
    },
    sceneSection: 'They do not',
};

export default function Variant2b() {
    return <DecoLanding variant="2b" content={VANISHED} art={ART} />;
}
