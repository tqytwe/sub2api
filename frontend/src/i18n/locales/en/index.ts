import securityRecords from './securityRecords'
import tokenGuardV2 from './tokenGuardV2'
import adminAccessKeys from './adminAccessKeys'
import landing from './landing'
import common from './common'
import apiKeyModelPolicy from './apiKeyModelPolicy'
import dashboard from './dashboard'
import pelicanShowcase from './pelicanShowcase'
import pelicanTests from './pelicanTests'
import modelTrace from './modelTrace'
import accountTestTiming from './accountTestTiming'
import channelMonitorV2 from './channelMonitorV2'
import channelMonitorV3 from './channelMonitorV3'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'

export default {
  securityRecords,
  apiKeyModelPolicy,
  tokenGuardV2,
  adminAccessKeys,
  ...landing,
  ...common,
  ...dashboard,
  ...pelicanShowcase,
  pelicanTests,
  modelTrace,
  accountTestTiming,
  ...channelMonitorV2,
  ...channelMonitorV3,
  ...batchImage,
  admin,
  ...misc,
}
