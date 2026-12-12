"""Named sample presets. Values are examples for the write-up."""

PRESETS = {
    'ESP': 'Preset ESP on the Delta Force page.',
    'Aimbot': 'Preset Aimbot on the Delta Force page.',
    'Extraction Radar 4th': 'Delta Force entry called Extraction Radar 4th.',
}


def names():
    return list(PRESETS)


def get(name):
    return PRESETS[name]
# rvv2-6b40
