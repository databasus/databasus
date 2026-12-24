## Necessity review

Before reading the proposed solution, derive the simplest path from the user's decisions and existing contracts using the simplest solution rule in `openspec/config.yaml`. Compare the plan with that path. What specifically breaks if each extra mechanism disappears? Block confirmed scope expansion and remove work needed only for it, including dependent safeguards and fixtures.

Challenge extra checks and their fixtures together. Check what the producer already guarantees and whether a failed operation leaves only disposable output that can be rebuilt safely.

Block a verified, materially simpler equivalent even when the draft rejects it without a concrete reason. Name its location, removable work and surviving safeguards. Leave changes of agreed guarantees to the user. Respect user rejections and skip guesses and small savings.
