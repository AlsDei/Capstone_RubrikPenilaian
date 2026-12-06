import KomponenSection from './kelola/KomponenSection'
import PenugasanSection from './kelola/PenugasanSection'
import RubrikSection from './kelola/RubrikSection'

export default function KelolaPage() {
    return (
        <section>
            <h1 className="mb-4 text-xl font-semibold">Kelola Rubrik dan Penugasan</h1>
            <RubrikSection />
            <KomponenSection />
            <PenugasanSection />
        </section>
    )
}
