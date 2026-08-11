package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class FindScenesSegmentationStrategy(
    public val raw: String,
) {
    @SerialName("editorial_beats") EDITORIAL_BEATS("editorial_beats"),
    @SerialName("topic_changes") TOPIC_CHANGES("topic_changes"),
    @SerialName("visual_transitions") VISUAL_TRANSITIONS("visual_transitions"),
    @SerialName("action_progression") ACTION_PROGRESSION("action_progression"),
    @SerialName("instructional_steps") INSTRUCTIONAL_STEPS("instructional_steps"),
}
