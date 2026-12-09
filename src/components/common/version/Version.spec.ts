import { mount } from '@vue/test-utils';
import packageJSON from '../../../../package.json';
import Version from './Version.vue';

it('displays the package version', () => {
  expect(mount(Version).text()).toBe(`Version ${packageJSON.version}`);
});
