package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class WebhookFindKeyMomentsJob_Parameters_OutputSteering_SelectionStrategy(
    public val raw: String,
) {
    @SerialName("standalone_hooks") STANDALONE_HOOKS("standalone_hooks"),
    @SerialName("educational_takeaways") EDUCATIONAL_TAKEAWAYS("educational_takeaways"),
    @SerialName("story_beats") STORY_BEATS("story_beats"),
    @SerialName("product_moments") PRODUCT_MOMENTS("product_moments"),
    @SerialName("speaker_highlights") SPEAKER_HIGHLIGHTS("speaker_highlights"),
}
