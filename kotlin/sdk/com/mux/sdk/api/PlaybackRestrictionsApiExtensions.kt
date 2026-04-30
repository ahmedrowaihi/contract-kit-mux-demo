package com.mux.sdk.api

import com.mux.sdk.models.*
import okhttp3.Response

/** GET /video/v1/playback-restrictions */
public suspend fun PlaybackRestrictionsApi.listPlaybackRestrictions(
    page: Int?,
    limit: Int?
): ListPlaybackRestrictionsResponse {
    return this.listPlaybackRestrictions(page = page, limit = limit, options = RequestOptions())
}

/** GET /video/v1/playback-restrictions */
public suspend fun PlaybackRestrictionsApi.listPlaybackRestrictionsWithResponse(
    page: Int?,
    limit: Int?
): Pair<ListPlaybackRestrictionsResponse, Response> {
    return this.listPlaybackRestrictionsWithResponse(page = page, limit = limit, options = RequestOptions())
}

/** POST /video/v1/playback-restrictions */
public suspend fun PlaybackRestrictionsApi.createPlaybackRestriction(
    body: CreatePlaybackRestrictionRequest
): PlaybackRestrictionResponse {
    return this.createPlaybackRestriction(body = body, options = RequestOptions())
}

/** POST /video/v1/playback-restrictions */
public suspend fun PlaybackRestrictionsApi.createPlaybackRestrictionWithResponse(
    body: CreatePlaybackRestrictionRequest
): Pair<PlaybackRestrictionResponse, Response> {
    return this.createPlaybackRestrictionWithResponse(body = body, options = RequestOptions())
}

/** GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
public suspend fun PlaybackRestrictionsApi.getPlaybackRestriction(
    PLAYBACKRESTRICTIONID: String
): PlaybackRestrictionResponse {
    return this.getPlaybackRestriction(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, options = RequestOptions())
}

/** GET /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
public suspend fun PlaybackRestrictionsApi.getPlaybackRestrictionWithResponse(
    PLAYBACKRESTRICTIONID: String
): Pair<PlaybackRestrictionResponse, Response> {
    return this.getPlaybackRestrictionWithResponse(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, options = RequestOptions())
}

/** DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
public suspend fun PlaybackRestrictionsApi.deletePlaybackRestriction(
    PLAYBACKRESTRICTIONID: String
) {
    this.deletePlaybackRestriction(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, options = RequestOptions())
}

/** DELETE /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID} */
public suspend fun PlaybackRestrictionsApi.deletePlaybackRestrictionWithResponse(
    PLAYBACKRESTRICTIONID: String
): Response {
    return this.deletePlaybackRestrictionWithResponse(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, options = RequestOptions())
}

/** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer */
public suspend fun PlaybackRestrictionsApi.updateReferrerDomainRestriction(
    PLAYBACKRESTRICTIONID: String,
    body: UpdateReferrerDomainRestrictionRequest
): PlaybackRestrictionResponse {
    return this.updateReferrerDomainRestriction(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, body = body, options = RequestOptions())
}

/** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/referrer */
public suspend fun PlaybackRestrictionsApi.updateReferrerDomainRestrictionWithResponse(
    PLAYBACKRESTRICTIONID: String,
    body: UpdateReferrerDomainRestrictionRequest
): Pair<PlaybackRestrictionResponse, Response> {
    return this.updateReferrerDomainRestrictionWithResponse(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, body = body, options = RequestOptions())
}

/** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent */
public suspend fun PlaybackRestrictionsApi.updateUserAgentRestriction(
    PLAYBACKRESTRICTIONID: String,
    body: UpdateUserAgentRestrictionRequest
): PlaybackRestrictionResponse {
    return this.updateUserAgentRestriction(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, body = body, options = RequestOptions())
}

/** PUT /video/v1/playback-restrictions/{PLAYBACK_RESTRICTION_ID}/user_agent */
public suspend fun PlaybackRestrictionsApi.updateUserAgentRestrictionWithResponse(
    PLAYBACKRESTRICTIONID: String,
    body: UpdateUserAgentRestrictionRequest
): Pair<PlaybackRestrictionResponse, Response> {
    return this.updateUserAgentRestrictionWithResponse(PLAYBACKRESTRICTIONID = PLAYBACKRESTRICTIONID, body = body, options = RequestOptions())
}
