package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

public interface PlaybackRestrictionsApi {
    /** GET /video/v1/playback-restrictions */
    suspend fun listPlaybackRestrictions(
        page: Int?,
        limit: Int?,
        options: RequestOptions
    ): ListPlaybackRestrictionsResponse

    /** GET /video/v1/playback-restrictions */
    suspend fun listPlaybackRestrictionsWithResponse(
        page: Int?,
        limit: Int?,
        options: RequestOptions
    ): Pair<ListPlaybackRestrictionsResponse, Response>

    /** POST /video/v1/playback-restrictions */
    suspend fun createPlaybackRestriction(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions
    ): PlaybackRestrictionResponse

    /** POST /video/v1/playback-restrictions */
    suspend fun createPlaybackRestrictionWithResponse(
        body: CreatePlaybackRestrictionRequest,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response>

    /** GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    suspend fun getPlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ): PlaybackRestrictionResponse

    /** GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    suspend fun getPlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response>

    /** DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    suspend fun deletePlaybackRestriction(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    )

    /** DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
    suspend fun deletePlaybackRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        options: RequestOptions
    ): Response

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer */
    suspend fun updateReferrerDomainRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions
    ): PlaybackRestrictionResponse

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer */
    suspend fun updateReferrerDomainRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateReferrerDomainRestrictionRequest,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response>

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent */
    suspend fun updateUserAgentRestriction(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions
    ): PlaybackRestrictionResponse

    /** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent */
    suspend fun updateUserAgentRestrictionWithResponse(
        PLAYBACKRESTRICTIONID: String,
        body: UpdateUserAgentRestrictionRequest,
        options: RequestOptions
    ): Pair<PlaybackRestrictionResponse, Response>
}
