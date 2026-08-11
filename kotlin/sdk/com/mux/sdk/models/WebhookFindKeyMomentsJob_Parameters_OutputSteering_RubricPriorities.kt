package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookFindKeyMomentsJob_Parameters_OutputSteering_RubricPriorities(
    public val raw: String,
) {
    @SerialName("clarity_in_isolation") CLARITY_IN_ISOLATION("clarity_in_isolation"),
    @SerialName("emotional_intensity") EMOTIONAL_INTENSITY("emotional_intensity"),
    @SerialName("novelty") NOVELTY("novelty"),
    @SerialName("soundbite_quality") SOUNDBITE_QUALITY("soundbite_quality"),
}
