package com.mux.sdk.models

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Serializable
public enum class NodeStateWaitingForSourceWorkflow_WorkflowName(
    public val raw: String,
) {
    @SerialName("summarize") SUMMARIZE("summarize"),
    @SerialName("moderate") MODERATE("moderate"),
    @SerialName("generate-chapters") GENERATE_CHAPTERS("generate-chapters"),
    @SerialName("find-scenes") FIND_SCENES("find-scenes"),
    @SerialName("edit-captions") EDIT_CAPTIONS("edit-captions"),
    @SerialName("translate-captions") TRANSLATE_CAPTIONS("translate-captions"),
    @SerialName("translate-audio") TRANSLATE_AUDIO("translate-audio"),
    @SerialName("ask-questions") ASK_QUESTIONS("ask-questions"),
    @SerialName("find-key-moments") FIND_KEY_MOMENTS("find-key-moments"),
    @SerialName("generate-engagement-insights") GENERATE_ENGAGEMENT_INSIGHTS("generate-engagement-insights"),
    @SerialName("generate-premium-captions") GENERATE_PREMIUM_CAPTIONS("generate-premium-captions"),
    @SerialName("find-best-thumbnails") FIND_BEST_THUMBNAILS("find-best-thumbnails"),
}
